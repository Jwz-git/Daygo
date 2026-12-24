#import <AppKit/AppKit.h>
#import <Sparkle/Sparkle.h>
#import "../../internal/platform/darwin/sparkle/updater_user_driver.h"
#include "../../internal/platform/darwin/sparkle/updater_bridge.h"
#include "daygo_update_window.h"

/* Invoke the production delegate and user driver with anonymous callback
   inputs. No updater scheduler, installation process, network request, screen
   capture, or Daygo data is opened, and the window is replaced by a recorder. */
static BOOL owner;
static BOOL prepareFails;
static BOOL recording;
static BOOL prepared;
static NSUInteger prepareCalls;
static NSUInteger relaunchCalls;
static NSUInteger resumeCalls;
static SPUUpdater *fixtureUpdater;
static SUAppcastItem *fixtureItem;

void dgGoUpdaterFound(char *version) {}
int32_t dgGoUpdaterCanInstall(void) { return owner ? 1 : 0; }
int32_t dgGoUpdaterPrepare(void) {
    prepareCalls++;
    if (prepareFails) return -1;
    prepared = YES;
    recording = NO;
    return 0;
}
void dgGoUpdaterCancelled(void) {
    if (prepared) {
        prepared = NO;
        recording = YES;
        resumeCalls++;
    }
}
void dgGoUpdaterWillRelaunch(void) { relaunchCalls++; }

/* The window side of daygo_update_window.h. */
static NSDictionary *shown;
static uint32_t shownAs;
static NSUInteger showCalls;
static dg_update_window_action_callback_v1 windowAction;
static void *windowContext;
static void require(BOOL condition, const char *message);
/* The window decodes strictly: a 0 or 1 where it expects a boolean makes it
   refuse the whole content. Hold every content to the same types. */
static BOOL has_window_types(NSDictionary *content) {
    NSSet *flags = [NSSet setWithObjects:@"showsProgress", @"optionOn", @"closable", nil];
    NSArray *texts = @[@"windowTitle", @"badge", @"title", @"fromVersion", @"toVersion", @"message", @"detail", @"link",
                       @"progressText", @"option", @"primary", @"secondary", @"tertiary"];
    if (content.count != flags.count + texts.count + 1) return NO;
    for (NSString *key in flags) {
        if (content[key] == nil || CFGetTypeID((__bridge CFTypeRef)content[key]) != CFBooleanGetTypeID()) return NO;
    }
    for (NSString *key in texts) {
        if (![content[key] isKindOfClass:NSString.class]) return NO;
    }
    id progress = content[@"progress"];
    return [progress isKindOfClass:NSNumber.class] && CFGetTypeID((__bridge CFTypeRef)progress) != CFBooleanGetTypeID();
}
int32_t dg_update_window_show(uint32_t abi, const char *json, uint32_t presentation,
                              dg_update_window_action_callback_v1 action, void *context) {
    shown = [NSJSONSerialization JSONObjectWithData:[NSData dataWithBytes:json length:strlen(json)] options:0 error:nil];
    require(has_window_types(shown), "the window would refuse this content");
    shownAs = presentation;
    showCalls++;
    windowAction = action;
    windowContext = context;
    return 0;
}
int32_t dg_update_window_set_theme(uint32_t abi, uint32_t theme) { return 0; }
void dg_update_window_close(void) { shown = nil; }

@interface DGFixtureUpdateState : NSObject
@property SPUUserUpdateStage stage;
@property BOOL userInitiated;
@end
@interface DGFixtureItem : NSObject
@property (getter=isInformationOnlyUpdate) BOOL informationOnlyUpdate;
@property (getter=isCriticalUpdate) BOOL criticalUpdate;
@property (getter=isMajorUpgrade) BOOL majorUpgrade;
@property (copy) NSString *displayVersionString;
@property (copy) NSString *versionString;
@property (copy) NSURL *infoURL;
@end
@implementation DGFixtureItem
@end
@interface DGFixtureUpdater : NSObject
@property BOOL allowsAutomaticUpdates;
@property BOOL automaticallyDownloadsUpdates;
@end
@implementation DGFixtureUpdater
@end
@implementation DGFixtureUpdateState
@end

static void reset(void) {
    owner = YES;
    prepareFails = NO;
    recording = YES;
    prepared = NO;
    prepareCalls = 0;
    relaunchCalls = 0;
    resumeCalls = 0;
}
static void require(BOOL condition, const char *message) {
    if (!condition) {
        fprintf(stderr, "updater fixture failed: %s\n", message);
        exit(1);
    }
}
static void choose(id<SPUUpdaterDelegate> delegate, SPUUserUpdateChoice choice, SPUUserUpdateStage stage) {
    DGFixtureUpdateState *state = [DGFixtureUpdateState new];
    state.stage = stage;
    [delegate updater:fixtureUpdater userDidMakeChoice:choice forUpdate:fixtureItem state:(SPUUserUpdateState *)state];
}

static void press(uint32_t action) { windowAction(action, windowContext); }

static void check_user_driver(void) {
    [NSApplication sharedApplication];
    DGDaygoUserDriver *driver = [DGDaygoUserDriver new];
    DGFixtureUpdater *settings = [DGFixtureUpdater new];
    settings.allowsAutomaticUpdates = YES;
    driver.updater = (SPUUpdater *)settings;

    // Every label stands for itself, so a check below names the copy it expects.
    NSArray<NSString *> *keys = [DGDaygoUserDriver performSelector:@selector(labelKeys)];
    NSMutableDictionary *labels = [NSMutableDictionary dictionaryWithObjects:keys forKeys:keys];
    require([driver setLabels:labels], "a complete bundle must be accepted");
    labels[@"later"] = @"";
    require(![driver setLabels:labels], "an incomplete bundle must be refused");

    __block NSUInteger cancels = 0;
    [driver showUserInitiatedUpdateCheckWithCancellation:^{ cancels++; }];
    require([shown[@"title"] isEqual:@"checkingTitle"] && [shown[@"progress"] doubleValue] < 0 && shownAs == DG_UPDATE_WINDOW_FOCUS,
            "a user's check must be shown in focus");
    press(DG_UPDATE_WINDOW_SECONDARY);
    press(DG_UPDATE_WINDOW_SECONDARY);
    require(cancels == 1 && shown == nil, "cancelling a check must answer once and close");

    DGFixtureItem *item = [DGFixtureItem new];
    item.displayVersionString = @"9.9.9";
    item.infoURL = [NSURL URLWithString:@"https://fixture.invalid/release"];
    DGFixtureUpdateState *state = [DGFixtureUpdateState new];
    state.userInitiated = YES;
    __block NSUInteger replies = 0;
    __block SPUUserUpdateChoice reply = SPUUserUpdateChoiceSkip;
    void (^answer)(SPUUserUpdateChoice) = ^(SPUUserUpdateChoice choice) { replies++; reply = choice; };
    void (^find)(void) = ^{
        replies = 0;
        [driver showUpdateFoundWithAppcastItem:(SUAppcastItem *)item state:(SPUUserUpdateState *)state reply:answer];
    };

    find();
    require([shown[@"toVersion"] isEqual:@"9.9.9"] && [shown[@"primary"] isEqual:@"download"] &&
            [shown[@"secondary"] isEqual:@"later"] && [shown[@"tertiary"] isEqual:@"skip"] &&
            [shown[@"link"] isEqual:@"releaseNotes"] && [shown[@"option"] isEqual:@"autoDownload"],
            "a new version must offer download, later, skip, notes and automatic downloads");
    press(DG_UPDATE_WINDOW_OPTION_ON);
    require(settings.automaticallyDownloadsUpdates && replies == 0, "the option must be saved without answering");
    press(DG_UPDATE_WINDOW_PRIMARY);
    press(DG_UPDATE_WINDOW_PRIMARY);
    require(replies == 1 && reply == SPUUserUpdateChoiceInstall && shown != nil, "download must answer once and keep the window");
    find();
    press(DG_UPDATE_WINDOW_CLOSE);
    require(replies == 1 && reply == SPUUserUpdateChoiceDismiss && shown == nil, "closing must postpone the update");
    find();
    press(DG_UPDATE_WINDOW_TERTIARY);
    require(replies == 1 && reply == SPUUserUpdateChoiceSkip && shown == nil, "skip must skip");

    state.stage = SPUUserUpdateStageInstalling;
    find();
    require([shown[@"primary"] isEqual:@"installRelaunch"] && [shown[@"secondary"] isEqual:@"installOnQuit"],
            "an update waiting for quit must say so");
    state.stage = SPUUserUpdateStageNotDownloaded;
    item.criticalUpdate = YES;
    find();
    require([shown[@"secondary"] isEqual:@""] && [shown[@"tertiary"] isEqual:@""], "a critical update must not offer to be skipped");
    item.criticalUpdate = NO;
    item.infoURL = [NSURL URLWithString:@"file:///fixture"];
    find();
    require([shown[@"link"] isEqual:@""], "only an https page may be linked");

    // A scheduled find never takes focus from another app.
    state.userInitiated = NO;
    [driver dismissUpdateInstallation];
    NSUInteger before = showCalls;
    find();
    require(showCalls == before, "a regular app must wait until the user returns");
    [NSNotificationCenter.defaultCenter postNotificationName:NSApplicationDidBecomeActiveNotification object:NSApp];
    require(showCalls == before + 1 && shownAs == DG_UPDATE_WINDOW_FOCUS, "returning to the app must show the update");
    [NSNotificationCenter.defaultCenter postNotificationName:NSApplicationDidBecomeActiveNotification object:NSApp];
    require(showCalls == before + 1, "the update must be brought forward once");
    [driver dismissUpdateInstallation];
    [NSApp setActivationPolicy:NSApplicationActivationPolicyAccessory];
    [driver setValue:[NSDate distantPast] forKey:@"opportuneSince"];
    find();
    require(shownAs == DG_UPDATE_WINDOW_BACKGROUND, "a menu-bar app must show the update without focus");
    before = showCalls;
    [driver showUpdateInFocus];
    require(showCalls == before + 1 && shownAs == DG_UPDATE_WINDOW_FOCUS, "a second check must focus the open update");
    [driver dismissUpdateInstallation];

    cancels = 0;
    [driver showDownloadInitiatedWithCancellation:^{ cancels++; }];
    require([shown[@"progress"] doubleValue] < 0, "an unknown length must not claim progress");
    [driver showDownloadDidReceiveExpectedContentLength:4000000];
    [driver showDownloadDidReceiveDataOfLength:1000000];
    require([shown[@"progress"] doubleValue] == 0.25 && [shown[@"progressText"] length] > 0, "progress must follow the bytes received");
    before = showCalls;
    [driver showDownloadDidReceiveDataOfLength:1];
    require(showCalls == before, "an invisible change must not redraw");
    [driver showDownloadDidReceiveDataOfLength:9000000];
    require([shown[@"progress"] doubleValue] == 1, "a wrong length must not exceed the whole");
    press(DG_UPDATE_WINDOW_SECONDARY);
    [driver showDownloadDidReceiveDataOfLength:1000000];
    require(cancels == 1 && shown == nil, "data after a cancel must not reopen the window");

    [driver showDownloadDidStartExtractingUpdate];
    [driver showExtractionReceivedProgress:0.5];
    require([shown[@"title"] isEqual:@"extractingTitle"] && [shown[@"progress"] doubleValue] == 0.5 && [shown[@"secondary"] isEqual:@""],
            "extraction cannot be cancelled");
    replies = 0;
    [driver showReadyToInstallAndRelaunch:answer];
    press(DG_UPDATE_WINDOW_SECONDARY);
    require(replies == 1 && reply == SPUUserUpdateChoiceDismiss && shown == nil, "install on quit must keep the app running");
    replies = 0;
    [driver showReadyToInstallAndRelaunch:answer];
    press(DG_UPDATE_WINDOW_PRIMARY);
    require(replies == 1 && reply == SPUUserUpdateChoiceInstall && [shown[@"title"] isEqual:@"installingTitle"], "restart must be confirmed once");
    __block NSUInteger retries = 0;
    [driver showInstallingUpdateWithApplicationTerminated:NO retryTerminatingApplication:^{ retries++; }];
    require(shown == nil, "an app that is still running must not claim to be installing");
    [driver showUpdateInFocus];
    press(DG_UPDATE_WINDOW_PRIMARY);
    require(retries == 1, "another check must offer the restart again");
    [driver dismissUpdateInstallation];

    __block NSUInteger acknowledged = 0;
    NSError *none = [NSError errorWithDomain:SUSparkleErrorDomain code:SUNoUpdateError
                                    userInfo:@{SPUNoUpdateFoundReasonKey: @(SPUNoUpdateFoundReasonOnLatestVersion)}];
    [driver showUpdateNotFoundWithError:none acknowledgement:^{ acknowledged++; }];
    require([shown[@"title"] isEqual:@"upToDateTitle"] && [shown[@"badge"] isEqual:@"success"] && acknowledged == 0,
            "the latest version must be reported as current");
    press(DG_UPDATE_WINDOW_PRIMARY);
    require(acknowledged == 1 && shown == nil, "the result must be acknowledged once it is read");
    NSError *old = [NSError errorWithDomain:SUSparkleErrorDomain code:SUNoUpdateError
                                   userInfo:@{SPUNoUpdateFoundReasonKey: @(SPUNoUpdateFoundReasonSystemIsTooOld),
                                              NSLocalizedRecoverySuggestionErrorKey: @"fixture reason"}];
    [driver showUpdateNotFoundWithError:old acknowledgement:^{ acknowledged++; }];
    require([shown[@"title"] isEqual:@"unavailableTitle"] && [shown[@"detail"] isEqual:@"fixture reason"],
            "an unsupported system must not be reported as current");
    press(DG_UPDATE_WINDOW_CLOSE);
    require(acknowledged == 2, "closing must acknowledge too");

    [driver showUpdaterError:[NSError errorWithDomain:DGDaygoUpdaterErrorDomain code:1 userInfo:@{NSLocalizedDescriptionKey: @"fixture refusal"}]
             acknowledgement:^{ acknowledged++; }];
    require([shown[@"message"] isEqual:@"fixture refusal"] && [shown[@"detail"] isEqual:@""], "a refusal must show its own copy");
    [driver dismissUpdateInstallation];
    [driver showUpdaterError:[NSError errorWithDomain:SUSparkleErrorDomain code:SUDownloadError userInfo:@{NSLocalizedDescriptionKey: @"fixture cause"}]
             acknowledgement:^{ acknowledged++; }];
    require([shown[@"message"] isEqual:@"errorBody"] && [shown[@"detail"] isEqual:@"fixture cause"], "an error must keep its cause");
    [driver dismissUpdateInstallation];
    require(acknowledged == 2 && shown == nil, "a dismissed session must not be answered");

    __block SUUpdatePermissionResponse *permission = nil;
    [driver showUpdatePermissionRequest:[[SPUUpdatePermissionRequest alloc] initWithSystemProfile:@[]]
                                  reply:^(SUUpdatePermissionResponse *response) { permission = response; }];
    require([shown[@"closable"] isEqual:@NO], "the first question needs an explicit answer");
    press(DG_UPDATE_WINDOW_SECONDARY);
    require(permission != nil && !permission.automaticUpdateChecks && !permission.sendSystemProfile, "not now must leave checks off");
}

/* Refusing the restart makes Sparkle end its session without an error: it asks
   the delegate, then only calls dismissUpdateInstallation. */
static void check_restart_refusal(id<SPUUpdaterDelegate> delegate) {
    DGDaygoUserDriver *driver = [DGDaygoUserDriver new];
    NSArray<NSString *> *keys = [DGDaygoUserDriver performSelector:@selector(labelKeys)];
    require([driver setLabels:[NSDictionary dictionaryWithObjects:keys forKeys:keys]], "a complete bundle must be accepted");
    [(NSObject *)delegate setValue:driver forKey:@"userDriver"];
    dg_updater_set_install_refused_message("fixture refusal");
    void (^restart)(void) = ^{
        [driver showReadyToInstallAndRelaunch:^(SPUUserUpdateChoice choice) {
            if (![delegate updaterShouldRelaunchApplication:fixtureUpdater]) [driver dismissUpdateInstallation];
        }];
        press(DG_UPDATE_WINDOW_PRIMARY);
    };

    reset();
    prepareFails = YES;
    restart();
    require([shown[@"title"] isEqual:@"errorTitle"] && [shown[@"message"] isEqual:@"saveFailedBody"] &&
            [shown[@"badge"] isEqual:@"warning"] && [shown[@"closable"] isEqual:@YES],
            "a recording that could not be saved must be explained");
    press(DG_UPDATE_WINDOW_PRIMARY);
    require(shown == nil, "the explanation must close once it is read");

    reset();
    restart();
    require([shown[@"title"] isEqual:@"installingTitle"], "a restart that goes ahead must not show a refusal");
    [driver dismissUpdateInstallation];
    require(shown == nil, "an explained refusal must not come back");

    reset();
    owner = NO;
    restart();
    require([shown[@"message"] isEqual:@"fixture refusal"] && prepareCalls == 0, "a lost ownership must show its own copy");
    [driver showUserInitiatedUpdateCheckWithCancellation:^{}];
    require([shown[@"title"] isEqual:@"checkingTitle"], "another check must replace the explanation");
    [driver dismissUpdateInstallation];
    require(shown == nil, "the next session must close normally");
}

int main(void) {
    @autoreleasepool {
        id<SPUUpdaterDelegate> delegate = [NSClassFromString(@"DGDaygoUpdaterDelegate") new];
        require(delegate != nil, "production delegate must exist");
        // These callbacks do not inspect the updater/item. Use non-null marker
        // objects without constructing Sparkle's network or installation state.
        fixtureUpdater = (SPUUpdater *)[NSObject new];
        fixtureItem = (SUAppcastItem *)[NSObject new];

        for (NSNumber *kind in @[@(SPUUpdateCheckUpdates), @(SPUUpdateCheckUpdatesInBackground), @(SPUUpdateCheckUpdateInformation)]) {
            reset();
            NSError *error = nil;
            require([delegate updater:fixtureUpdater shouldProceedWithUpdate:fixtureItem updateCheck:kind.integerValue error:&error], "owner may discover an update");
            require(error == nil && prepareCalls == 0 && recording && !prepared,
                    "discovery must leave recording and its start gate unchanged");
        }

        reset();
        choose(delegate, SPUUserUpdateChoiceInstall, SPUUserUpdateStageNotDownloaded);
        require(prepareCalls == 0 && recording && !prepared, "choosing download must keep recording");
        choose(delegate, SPUUserUpdateChoiceInstall, SPUUserUpdateStageDownloaded);
        require(prepareCalls == 0 && recording && !prepared, "extracting a download must keep recording");
        choose(delegate, SPUUserUpdateChoiceDismiss, SPUUserUpdateStageInstalling);
        require(prepareCalls == 0 && recording && !prepared, "install on quit must not stop a running app");

        reset();
        choose(delegate, SPUUserUpdateChoiceSkip, SPUUserUpdateStageNotDownloaded);
        choose(delegate, SPUUserUpdateChoiceDismiss, SPUUserUpdateStageDownloaded);
        [delegate updater:fixtureUpdater didAbortWithError:[NSError errorWithDomain:@"invalid.daygo.fixture" code:1 userInfo:nil]];
        require(prepareCalls == 0 && recording && resumeCalls == 0, "cancel before installation must not restart recording");

        require([delegate respondsToSelector:@selector(updaterShouldRelaunchApplication:)], "installation needs a late refusal callback");
        reset();
        require([delegate updaterShouldRelaunchApplication:fixtureUpdater], "finalized owner may install");
        require(prepareCalls == 1 && prepared && !recording && relaunchCalls == 0, "installation must finalize before authorizing termination");
        [delegate updaterWillRelaunchApplication:fixtureUpdater];
        require(relaunchCalls == 1, "Sparkle termination must be authorized");
        [delegate updater:fixtureUpdater didAbortWithError:[NSError errorWithDomain:@"invalid.daygo.fixture" code:2 userInfo:nil]];
        [delegate updater:fixtureUpdater didAbortWithError:[NSError errorWithDomain:@"invalid.daygo.fixture" code:2 userInfo:nil]];
        require(recording && !prepared && resumeCalls == 1, "installation abort must resume once");

        reset();
        prepareFails = YES;
        require(![delegate updaterShouldRelaunchApplication:fixtureUpdater], "failed finalization must refuse installation");
        require(prepareCalls == 1 && recording && !prepared && relaunchCalls == 0, "failure must leave the app usable without authorizing termination");
        prepareFails = NO;
        require([delegate updaterShouldRelaunchApplication:fixtureUpdater], "a later installation attempt may retry finalization");

        reset();
        owner = NO;
        NSError *error = nil;
        require(![delegate updater:fixtureUpdater shouldProceedWithUpdate:fixtureItem updateCheck:SPUUpdateCheckUpdates error:&error] && error != nil, "discovery must retain the ownership refusal");
        require(![delegate updaterShouldRelaunchApplication:fixtureUpdater], "installation must recheck ownership");
        require(prepareCalls == 0 && recording && !prepared && relaunchCalls == 0, "non-owner must not stop recording or terminate");

        printf("Sparkle production delegate: anonymous callback scenarios passed\n");
        check_user_driver();
        check_restart_refusal(delegate);
        printf("Sparkle production user driver: anonymous window scenarios passed\n");
    }
    return 0;
}
