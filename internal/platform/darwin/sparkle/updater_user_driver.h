#ifndef DAYGO_UPDATER_USER_DRIVER_H
#define DAYGO_UPDATER_USER_DRIVER_H
#import <Foundation/Foundation.h>
#import <Sparkle/Sparkle.h>

NS_ASSUME_NONNULL_BEGIN

/* The error domain of an install this process refused (docs/decisions/
   delivery-auto-update.md §4). Its description is already localized copy. */
extern NSString *const DGDaygoUpdaterErrorDomain;

/* Presents every Sparkle update state in Daygo's own window instead of
   Sparkle's standard alerts. It decides which copy and buttons a state shows
   and answers Sparkle; drawing is native/darwin/Sources/UpdateWindow*.swift. */
@interface DGDaygoUserDriver : NSObject <SPUUserDriver>
@property (nonatomic, weak, nullable) SPUUpdater *updater;
/* Localized copy pushed from Go. A bundle with a missing or empty entry is
   refused and the previous one stays. */
- (BOOL)setLabels:(NSDictionary<NSString *, NSString *> *)labels;
/* Called when the delegate is about to refuse the restart. Sparkle then ends
   the session without an error, so the window stays to say why. */
- (void)explainOwnershipRefusal:(nullable NSString *)message;
- (void)explainSaveFailure;
@end

NS_ASSUME_NONNULL_END
#endif
