//go:build darwin && cgo && daygo_updater

#import <AppKit/AppKit.h>
#import "updater_user_driver.h"
#include "daygo_update_window.h"

#if !__has_feature(objc_arc)
#error "the update driver needs -fobjc-arc (see the cgo flags in updater_darwin.go)"
#endif

NSString *const DGDaygoUpdaterErrorDomain = @"io.github.jwz-git.Daygo.updater";

/* A scheduled update may take focus only this soon after launch, or once the
   user has been away this long. Both match Sparkle's standard driver. */
static const NSTimeInterval kOpportuneInterval = 3;
static const CFTimeInterval kIdleInterval = 5 * 60;

@implementation DGDaygoUserDriver {
    NSDictionary<NSString *, NSString *> *_labels;
    NSDictionary *_content;
    NSDate *_opportuneSince;
    BOOL _waitingForActivation;

    dispatch_block_t _onPrimary;
    dispatch_block_t _onSecondary;
    dispatch_block_t _onTertiary;
    dispatch_block_t _onClose;
    dispatch_block_t _retryTermination;
    NSString *_refusal;
    NSURL *_link;

    uint64_t _expectedBytes;
    uint64_t _receivedBytes;
}

- (instancetype)init {
    if ((self = [super init])) _opportuneSince = [NSDate date];
    return self;
}

- (void)dealloc {
    [NSNotificationCenter.defaultCenter removeObserver:self];
}

+ (NSArray<NSString *> *)labelKeys {
    return @[
        @"windowTitle", @"permissionTitle", @"permissionBody", @"permissionAllow", @"permissionDeny",
        @"checkingTitle", @"availableTitle", @"availableBody", @"downloadedBody", @"manualBody",
        @"releaseNotes", @"autoDownload", @"download", @"install", @"installRelaunch", @"later",
        @"installOnQuit", @"skip", @"downloadingTitle", @"extractingTitle", @"readyTitle", @"readyBody",
        @"installingTitle", @"upToDateTitle", @"unavailableTitle", @"errorTitle", @"errorBody",
        @"saveFailedBody",
        @"cancel", @"close",
    ];
}

- (BOOL)setLabels:(NSDictionary<NSString *, NSString *> *)labels {
    for (NSString *key in DGDaygoUserDriver.labelKeys) {
        NSString *value = labels[key];
        if (![value isKindOfClass:NSString.class] || value.length == 0) return NO;
    }
    _labels = [labels copy];
    return YES;
}

/* Go pushes a complete bundle before the updater starts. */
- (NSString *)copy:(NSString *)key {
    return _labels[key] ?: @"Daygo";
}

#pragma mark Window

static void on_action(uint32_t action, void *context) {
    [(__bridge DGDaygoUserDriver *)context performAction:action];
}

- (void)present:(NSDictionary *)state as:(uint32_t)presentation {
    NSMutableDictionary *content = [@{
        @"windowTitle": [self copy:@"windowTitle"], @"badge": @"none", @"title": @"Daygo",
        @"fromVersion": @"", @"toVersion": @"", @"message": @"", @"detail": @"", @"link": @"",
        @"showsProgress": @NO, @"progress": @0, @"progressText": @"",
        @"option": @"", @"optionOn": @NO,
        @"primary": @"", @"secondary": @"", @"tertiary": @"", @"closable": @NO,
    } mutableCopy];
    [content addEntriesFromDictionary:state];
    // Download progress arrives far more often than it changes what is shown.
    if (presentation == DG_UPDATE_WINDOW_KEEP && [content isEqualToDictionary:_content]) return;
    _content = [content copy];
    if (_waitingForActivation && presentation == DG_UPDATE_WINDOW_KEEP) return;
    [self showContentAs:presentation];
}

- (void)showContentAs:(uint32_t)presentation {
    [self stopWaitingForActivation];
    NSData *data = [NSJSONSerialization dataWithJSONObject:_content options:0 error:nil];
    NSString *json = data == nil ? nil : [[NSString alloc] initWithData:data encoding:NSUTF8StringEncoding];
    if (json == nil || dg_update_window_show(DG_UPDATE_WINDOW_ABI_MAJOR, json.UTF8String, presentation,
                                             on_action, (__bridge void *)self) != 0) {
        NSLog(@"Daygo updater: the update window refused its content");
    }
}

- (void)performAction:(uint32_t)action {
    dispatch_block_t handler = nil;
    switch (action) {
        case DG_UPDATE_WINDOW_LINK:
            if (_link != nil) [NSWorkspace.sharedWorkspace openURL:_link];
            return;
        case DG_UPDATE_WINDOW_OPTION_OFF:
        case DG_UPDATE_WINDOW_OPTION_ON:
            self.updater.automaticallyDownloadsUpdates = action == DG_UPDATE_WINDOW_OPTION_ON;
            return;
        case DG_UPDATE_WINDOW_PRIMARY: handler = _onPrimary; break;
        case DG_UPDATE_WINDOW_SECONDARY: handler = _onSecondary; break;
        case DG_UPDATE_WINDOW_TERTIARY: handler = _onTertiary; break;
        case DG_UPDATE_WINDOW_CLOSE: handler = _onClose; break;
        default: return;
    }
    if (handler == nil) return;
    // Sparkle's replies are single use.
    [self clearHandlers];
    handler();
}

- (void)clearHandlers {
    _onPrimary = _onSecondary = _onTertiary = _onClose = nil;
}

- (void)closeWindow {
    [self stopWaitingForActivation];
    [self clearHandlers];
    _content = nil;
    _link = nil;
    dg_update_window_close();
}

/* Closes the window, then answers. */
- (dispatch_block_t)closing:(dispatch_block_t)answer {
    __weak typeof(self) weakSelf = self;
    return ^{
        [weakSelf closeWindow];
        answer();
    };
}

#pragma mark Focus

static BOOL is_background_app(void) {
    return NSApp.activationPolicy == NSApplicationActivationPolicyAccessory;
}

/* Sparkle calls this, when present, at launch and after the user changes an
   update setting: the moments at which a scheduled update may take focus. */
- (void)resetTimeSinceOpportuneUpdateNotice {
    _opportuneSince = [NSDate date];
}

/* A scheduled update must not interrupt. Same policy as Sparkle's standard
   driver: a menu-bar-only app shows the window without focus, a regular one
   waits until the user comes back to it. */
- (void)presentScheduled:(NSDictionary *)state {
    BOOL background = is_background_app();
    BOOL opportune = -_opportuneSince.timeIntervalSinceNow <= kOpportuneInterval;
    BOOL idle = !background && NSApp.isActive &&
        CGEventSourceSecondsSinceLastEventType(kCGEventSourceStateHIDSystemState, kCGAnyInputEventType) >= kIdleInterval;
    if (idle || (opportune && (background || NSApp.isActive))) {
        [self present:state as:DG_UPDATE_WINDOW_FOCUS];
    } else if (background) {
        [self present:state as:DG_UPDATE_WINDOW_BACKGROUND];
    } else {
        _waitingForActivation = YES;
        [NSNotificationCenter.defaultCenter addObserver:self selector:@selector(applicationDidBecomeActive:)
                                                   name:NSApplicationDidBecomeActiveNotification object:nil];
        [self present:state as:DG_UPDATE_WINDOW_KEEP];
    }
}

- (void)applicationDidBecomeActive:(NSNotification *)notification {
    if (_waitingForActivation && _content != nil) [self showContentAs:DG_UPDATE_WINDOW_FOCUS];
}

- (void)stopWaitingForActivation {
    if (!_waitingForActivation) return;
    _waitingForActivation = NO;
    [NSNotificationCenter.defaultCenter removeObserver:self name:NSApplicationDidBecomeActiveNotification object:nil];
}

- (void)showUpdateInFocus {
    if (_content != nil) {
        [self showContentAs:DG_UPDATE_WINDOW_FOCUS];
    } else if (_retryTermination != nil) {
        // The app was asked to quit for the installation but is still running.
        _onPrimary = _retryTermination;
        _onClose = [self closing:^{}];
        [self present:@{
            @"title": [self copy:@"readyTitle"], @"message": [self copy:@"readyBody"],
            @"primary": [self copy:@"installRelaunch"], @"closable": @YES,
        } as:DG_UPDATE_WINDOW_FOCUS];
    }
}

#pragma mark Permission and checking

- (void)showUpdatePermissionRequest:(SPUUpdatePermissionRequest *)request reply:(void (^)(SUUpdatePermissionResponse *))reply {
    dispatch_block_t (^answer)(BOOL) = ^(BOOL allowed) {
        return [self closing:^{
            reply([[SUUpdatePermissionResponse alloc] initWithAutomaticUpdateChecks:allowed sendSystemProfile:NO]);
        }];
    };
    _onPrimary = answer(YES);
    _onSecondary = answer(NO);
    [self present:@{
        @"title": [self copy:@"permissionTitle"], @"message": [self copy:@"permissionBody"],
        @"primary": [self copy:@"permissionAllow"], @"secondary": [self copy:@"permissionDeny"],
    } as:(is_background_app() || NSApp.isActive) ? DG_UPDATE_WINDOW_FOCUS : DG_UPDATE_WINDOW_BACKGROUND];
}

- (void)showUserInitiatedUpdateCheckWithCancellation:(void (^)(void))cancellation {
    _onSecondary = [self closing:cancellation];
    _onClose = _onSecondary;
    [self present:@{
        @"title": [self copy:@"checkingTitle"], @"showsProgress": @YES, @"progress": @-1,
        @"secondary": [self copy:@"cancel"], @"closable": @YES,
    } as:DG_UPDATE_WINDOW_FOCUS];
}

#pragma mark Found

- (void)showUpdateFoundWithAppcastItem:(SUAppcastItem *)item state:(SPUUserUpdateState *)state reply:(void (^)(SPUUserUpdateChoice))reply {
    BOOL manual = item.informationOnlyUpdate;
    BOOL downloaded = state.stage != SPUUserUpdateStageNotDownloaded;
    BOOL installing = state.stage == SPUUserUpdateStageInstalling;
    // A critical update offers no way to put it off besides closing the window.
    BOOL postponable = !(item.criticalUpdate && !item.majorUpgrade);
    NSURL *page = [item.infoURL.scheme.lowercaseString isEqualToString:@"https"] ? item.infoURL : nil;

    dispatch_block_t dismiss = [self closing:^{ reply(SPUUserUpdateChoiceDismiss); }];
    if (manual) {
        _onPrimary = page == nil ? nil : ^{
            [NSWorkspace.sharedWorkspace openURL:page];
            dismiss();
        };
    } else {
        _onPrimary = ^{ reply(SPUUserUpdateChoiceInstall); };
    }
    _onSecondary = postponable ? dismiss : nil;
    _onTertiary = postponable ? [self closing:^{ reply(SPUUserUpdateChoiceSkip); }] : nil;
    _onClose = dismiss;
    _link = page;

    NSString *primary = installing ? [self copy:@"installRelaunch"] : downloaded ? [self copy:@"install"] : [self copy:@"download"];
    if (manual) primary = page == nil ? @"" : [self copy:@"releaseNotes"];
    BOOL offersAutoDownload = !manual && self.updater.allowsAutomaticUpdates;
    NSDictionary *content = @{
        @"title": downloaded ? [self copy:@"readyTitle"] : [self copy:@"availableTitle"],
        @"fromVersion": DGCurrentVersion(),
        @"toVersion": item.displayVersionString ?: item.versionString,
        @"message": manual ? [self copy:@"manualBody"] : downloaded ? [self copy:@"downloadedBody"] : [self copy:@"availableBody"],
        @"link": (manual || page == nil) ? @"" : [self copy:@"releaseNotes"],
        @"option": offersAutoDownload ? [self copy:@"autoDownload"] : @"",
        // Not @(a && b): that boxes an int, and the window wants a JSON boolean.
        @"optionOn": (offersAutoDownload && self.updater.automaticallyDownloadsUpdates) ? @YES : @NO,
        @"primary": primary,
        @"secondary": !postponable ? @"" : installing ? [self copy:@"installOnQuit"] : [self copy:@"later"],
        @"tertiary": postponable ? [self copy:@"skip"] : @"",
        @"closable": @YES,
    };
    if (state.userInitiated) [self present:content as:DG_UPDATE_WINDOW_FOCUS];
    else [self presentScheduled:content];
}

static NSString *DGCurrentVersion(void) {
    NSString *version = [NSBundle.mainBundle objectForInfoDictionaryKey:@"CFBundleShortVersionString"];
    return [version isKindOfClass:NSString.class] ? version : @"";
}

/* The appcast carries no release notes; the window links to the release page. */
- (void)showUpdateReleaseNotesWithDownloadData:(SPUDownloadData *)downloadData {}
- (void)showUpdateReleaseNotesFailedToDownloadWithError:(NSError *)error {}

#pragma mark Results without an update

- (void)showUpdateNotFoundWithError:(NSError *)error acknowledgement:(void (^)(void))acknowledgement {
    SPUNoUpdateFoundReason reason = [error.userInfo[SPUNoUpdateFoundReasonKey] integerValue];
    BOOL current = reason == SPUNoUpdateFoundReasonOnLatestVersion || reason == SPUNoUpdateFoundReasonOnNewerThanLatestVersion;
    [self presentResult:@{
        @"badge": current ? @"success" : @"none",
        @"title": current ? [self copy:@"upToDateTitle"] : [self copy:@"unavailableTitle"],
        @"message": current ? [@"Daygo " stringByAppendingString:DGCurrentVersion()] : @"",
        // Rare refusals such as an unsupported system: only Sparkle knows why.
        @"detail": current ? @"" : (error.localizedRecoverySuggestion ?: error.localizedDescription),
    } acknowledgement:acknowledgement];
}

- (void)showUpdaterError:(NSError *)error acknowledgement:(void (^)(void))acknowledgement {
    BOOL refused = [error.domain isEqualToString:DGDaygoUpdaterErrorDomain];
    [self presentResult:@{
        @"badge": @"warning",
        @"title": [self copy:@"errorTitle"],
        @"message": refused ? error.localizedDescription : [self copy:@"errorBody"],
        @"detail": refused ? @"" : error.localizedDescription,
    } acknowledgement:acknowledgement];
}

/* The session stays open until the user has read the result, so a second check
   brings this window back instead of starting over. */
- (void)presentResult:(NSDictionary *)state acknowledgement:(void (^)(void))acknowledgement {
    _link = nil;
    _onTertiary = nil;
    _onSecondary = nil;
    _onPrimary = [self closing:acknowledgement];
    _onClose = _onPrimary;
    NSMutableDictionary *content = [state mutableCopy];
    content[@"primary"] = [self copy:@"close"];
    content[@"closable"] = @YES;
    [self present:content as:DG_UPDATE_WINDOW_FOCUS];
}

#pragma mark Download and installation

- (void)showDownloadInitiatedWithCancellation:(void (^)(void))cancellation {
    _expectedBytes = _receivedBytes = 0;
    [self clearHandlers];
    _onSecondary = [self closing:cancellation];
    [self presentDownload];
}

- (void)showDownloadDidReceiveExpectedContentLength:(uint64_t)expectedContentLength {
    _expectedBytes = expectedContentLength;
    [self presentDownload];
}

- (void)showDownloadDidReceiveDataOfLength:(uint64_t)length {
    _receivedBytes += length;
    [self presentDownload];
}

- (void)presentDownload {
    // After Cancel, data already in flight must not bring the window back.
    if (_onSecondary == nil) return;
    NSByteCountFormatter *formatter = [NSByteCountFormatter new];
    formatter.zeroPadsFractionDigits = YES;
    NSString *received = [formatter stringFromByteCount:(long long)_receivedBytes];
    // The announced length may be wrong; never show more than the whole.
    uint64_t total = MAX(_expectedBytes, _receivedBytes);
    BOOL known = _expectedBytes > 0;
    [self present:@{
        @"title": [self copy:@"downloadingTitle"], @"showsProgress": @YES,
        @"progress": known ? @(round(1000.0 * (double)_receivedBytes / (double)total) / 1000.0) : @-1,
        @"progressText": known
            ? [NSString stringWithFormat:@"%@ / %@", received, [formatter stringFromByteCount:(long long)total]]
            : (_receivedBytes > 0 ? received : @""),
        @"secondary": [self copy:@"cancel"],
    } as:DG_UPDATE_WINDOW_KEEP];
}

- (void)showDownloadDidStartExtractingUpdate {
    [self clearHandlers];
    [self showExtractionReceivedProgress:0];
}

- (void)showExtractionReceivedProgress:(double)progress {
    [self present:@{
        @"title": [self copy:@"extractingTitle"], @"showsProgress": @YES, @"progress": @(round(progress * 100) / 100),
    } as:DG_UPDATE_WINDOW_KEEP];
}

- (void)showReadyToInstallAndRelaunch:(void (^)(SPUUserUpdateChoice))reply {
    __weak typeof(self) weakSelf = self;
    _onPrimary = ^{
        [weakSelf presentInstalling];
        reply(SPUUserUpdateChoiceInstall);
    };
    _onSecondary = [self closing:^{ reply(SPUUserUpdateChoiceDismiss); }];
    _onClose = _onSecondary;
    [self present:@{
        @"badge": @"success",
        @"title": [self copy:@"readyTitle"], @"message": [self copy:@"readyBody"],
        @"primary": [self copy:@"installRelaunch"], @"secondary": [self copy:@"installOnQuit"], @"closable": @YES,
    } as:DG_UPDATE_WINDOW_KEEP];
    [NSApp requestUserAttention:NSInformationalRequest];
}

- (void)presentInstalling {
    [self present:@{@"title": [self copy:@"installingTitle"], @"showsProgress": @YES, @"progress": @-1}
               as:DG_UPDATE_WINDOW_KEEP];
}

- (void)showInstallingUpdateWithApplicationTerminated:(BOOL)applicationTerminated retryTerminatingApplication:(void (^)(void))retryTerminatingApplication {
    if (applicationTerminated) {
        [self presentInstalling];
        return;
    }
    // The app may still refuse or delay quitting. Do not leave a window that
    // claims to be installing; another check offers the restart again.
    [self closeWindow];
    _retryTermination = [retryTerminatingApplication copy];
}

- (void)showUpdateInstalledAndRelaunched:(BOOL)relaunched acknowledgement:(void (^)(void))acknowledgement {
    [self closeWindow];
    acknowledgement();
}

- (void)explainOwnershipRefusal:(NSString *)message {
    _refusal = message.length > 0 ? [message copy] : [self copy:@"errorBody"];
}

- (void)explainSaveFailure {
    _refusal = [self copy:@"saveFailedBody"];
}

- (void)dismissUpdateInstallation {
    _retryTermination = nil;
    NSString *refusal = _refusal;
    _refusal = nil;
    if (refusal == nil) {
        [self closeWindow];
        return;
    }
    // The session is already over: closing this answers nobody.
    [self presentResult:@{
        @"badge": @"warning", @"title": [self copy:@"errorTitle"], @"message": refusal,
    } acknowledgement:^{}];
}
@end
