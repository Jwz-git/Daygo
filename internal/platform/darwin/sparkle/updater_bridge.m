//go:build darwin && cgo && daygo_updater

#import <Foundation/Foundation.h>
#import <Sparkle/Sparkle.h>
#import "updater_user_driver.h"
#include "updater_bridge.h"
#include "daygo_update_window.h"

#if !__has_feature(objc_arc)
#error "the updater bridge needs -fobjc-arc (see the cgo flags in updater_darwin.go)"
#endif

extern void dgGoUpdaterFound(char *version);
extern int32_t dgGoUpdaterCanInstall(void);
extern int32_t dgGoUpdaterPrepare(void);
extern void dgGoUpdaterCancelled(void);
extern void dgGoUpdaterWillRelaunch(void);

/* Localized by the frontend and pushed through Go (docs/05 §5.5.1): no copy of
   our own lives here. */
static NSString *installRefusedMessage;

@interface DGDaygoUpdaterDelegate : NSObject <SPUUpdaterDelegate>
@property (nonatomic, weak) DGDaygoUserDriver *userDriver;
@end

@implementation DGDaygoUpdaterDelegate
- (void)updater:(SPUUpdater *)updater didFindValidUpdate:(SUAppcastItem *)item {
    NSString *version = item.displayVersionString ?: item.versionString;
    dgGoUpdaterFound((char *)version.UTF8String);
}
- (BOOL)updater:(SPUUpdater *)updater
        shouldProceedWithUpdate:(SUAppcastItem *)item
        updateCheck:(SPUUpdateCheck)updateCheck
        error:(NSError * __autoreleasing *)error {
    /* This callback runs before Sparkle shows or downloads the update. Keep
       recording until the installer actually requests termination. */
    if (dgGoUpdaterCanInstall() != 0) return YES;
    if (error != NULL) {
        NSMutableDictionary *info = [NSMutableDictionary dictionary];
        if (installRefusedMessage.length > 0) {
            info[NSLocalizedDescriptionKey] = installRefusedMessage;
        }
        *error = [NSError errorWithDomain:DGDaygoUpdaterErrorDomain
                                     code:1
                                 userInfo:info];
    }
    return NO;
}
- (BOOL)updaterShouldRelaunchApplication:(SPUUpdater *)updater {
    /* Sparkle 2.10.0's installWithToolAndRelaunch checks this before sending
       its installation request, and aborts when it returns NO. Recheck owner
       and finalize here, after download/extraction and the user's decision. */
    if (dgGoUpdaterCanInstall() == 0) [self.userDriver explainOwnershipRefusal:installRefusedMessage];
    else if (dgGoUpdaterPrepare() == 0) return YES;
    else [self.userDriver explainSaveFailure];
    dgGoUpdaterCancelled();
    return NO;
}
- (void)updater:(SPUUpdater *)updater userDidMakeChoice:(SPUUserUpdateChoice)choice forUpdate:(SUAppcastItem *)item state:(SPUUserUpdateState *)state {
    if (choice == SPUUserUpdateChoiceSkip || (choice == SPUUserUpdateChoiceDismiss && state.stage != SPUUserUpdateStageInstalling)) {
        dgGoUpdaterCancelled();
    }
}
/* Sparkle calls -[NSApp terminate:] right after this. Go disarms any pending
   permission relaunch so only Sparkle starts the replacement process. */
- (void)updaterWillRelaunchApplication:(SPUUpdater *)updater {
    dgGoUpdaterWillRelaunch();
}
- (void)updater:(SPUUpdater *)updater didAbortWithError:(NSError *)error {
    dgGoUpdaterCancelled();
}
@end

static SPUUpdater *updater;
static DGDaygoUserDriver *userDriver;
static DGDaygoUpdaterDelegate *delegate;
static BOOL started;

static void on_main_sync(dispatch_block_t block) {
    if ([NSThread isMainThread]) block(); else dispatch_sync(dispatch_get_main_queue(), block);
}

int32_t dg_updater_start(void) {
    __block int32_t status = 0;
    on_main_sync(^{
        NSBundle *bundle = NSBundle.mainBundle;
        delegate = [DGDaygoUpdaterDelegate new];
        userDriver = [DGDaygoUserDriver new];
        delegate.userDriver = userDriver;
        updater = [[SPUUpdater alloc] initWithHostBundle:bundle applicationBundle:bundle userDriver:userDriver delegate:delegate];
        userDriver.updater = updater;
        if (updater == nil) status = -1;
    });
    return status;
}
void dg_updater_activate(void) {
    on_main_sync(^{
        NSError *error = nil;
        started = [updater startUpdater:&error];
        // Only a misconfigured bundle fails here. Checks then report the failure
        // to the settings page.
        if (!started) NSLog(@"Daygo updater did not start: %@ %ld", error.domain, (long)error.code);
    });
}
void dg_updater_stop(void) {
    on_main_sync(^{
        started = NO;
        updater = nil;
        userDriver = nil;
        delegate = nil;
        dg_update_window_close();
    });
}
int32_t dg_updater_check(int32_t interactive) {
    __block int32_t status = 0;
    on_main_sync(^{
        if (!started) { status = -1; return; }
        if (interactive) [updater checkForUpdates];
        else [updater checkForUpdatesInBackground];
    });
    return status;
}
int32_t dg_updater_automatic(void) { __block BOOL value; on_main_sync(^{ value = updater.automaticallyChecksForUpdates; }); return value ? 1 : 0; }
void dg_updater_set_automatic(int32_t enabled) { on_main_sync(^{ updater.automaticallyChecksForUpdates = enabled != 0; }); }
int32_t dg_updater_checking(void) { __block BOOL value; on_main_sync(^{ value = updater.sessionInProgress; }); return value ? 1 : 0; }
int64_t dg_updater_last_checked(void) { __block NSDate *date; on_main_sync(^{ date = updater.lastUpdateCheckDate; }); return date == nil ? 0 : (int64_t)date.timeIntervalSince1970; }

int32_t dg_updater_set_window_labels(const char *json_utf8) {
    if (json_utf8 == NULL) return -1;
    NSData *data = [NSData dataWithBytes:json_utf8 length:strlen(json_utf8)];
    NSDictionary *labels = [NSJSONSerialization JSONObjectWithData:data options:0 error:nil];
    if (![labels isKindOfClass:NSDictionary.class]) return -1;
    __block BOOL accepted = NO;
    on_main_sync(^{ accepted = [userDriver setLabels:labels]; });
    return accepted ? 0 : -1;
}
int32_t dg_updater_set_window_theme(uint32_t theme) {
    return dg_update_window_set_theme(DG_UPDATE_WINDOW_ABI_MAJOR, theme);
}

void dg_updater_set_install_refused_message(const char *message) {
    if (message == NULL) return;
    NSString *copy = [NSString stringWithUTF8String:message];
    /* An empty or undecodable push keeps the previous copy rather than blanking
       the dialog. The assignment runs on the main thread, which is also where
       the delegate reads it. */
    if (copy.length == 0) return;
    on_main_sync(^{ installRefusedMessage = copy; });
}
