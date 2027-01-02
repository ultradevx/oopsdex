// Gives a Mac without a screen a sharp one, as on a MacBook. It stays as long as this program runs.
#import <Cocoa/Cocoa.h>
@interface CGVirtualDisplayMode : NSObject
- (instancetype)initWithWidth:(unsigned int)w height:(unsigned int)h refreshRate:(double)r;
@end
@interface CGVirtualDisplaySettings : NSObject
@property(retain) NSArray *modes; @property unsigned int hiDPI;
@end
@interface CGVirtualDisplayDescriptor : NSObject
@property(retain) dispatch_queue_t queue; @property(retain) NSString *name;
@property unsigned int maxPixelsWide, maxPixelsHigh, serialNum, productID, vendorID;
@property CGSize sizeInMillimeters; @property CGPoint redPrimary, greenPrimary, bluePrimary, whitePoint;
@property(copy) void (^terminationHandler)(id, id);
@end
@interface CGVirtualDisplay : NSObject
- (instancetype)initWithDescriptor:(id)d; - (BOOL)applySettings:(id)s; @property(readonly) unsigned int displayID;
@end
int main(void) { @autoreleasepool {
  CGVirtualDisplayDescriptor *d = [NSClassFromString(@"CGVirtualDisplayDescriptor") new];
  d.queue = dispatch_get_main_queue(); d.name = @"Sharp"; d.maxPixelsWide = 3840; d.maxPixelsHigh = 2400; d.sizeInMillimeters = CGSizeMake(345, 215); d.serialNum = 1; d.productID = 0x1234; d.vendorID = 0x3456;
  d.redPrimary = CGPointMake(0.64, 0.33); d.greenPrimary = CGPointMake(0.3, 0.6); d.bluePrimary = CGPointMake(0.15, 0.06); d.whitePoint = CGPointMake(0.3127, 0.329);
  CGVirtualDisplay *v = [[NSClassFromString(@"CGVirtualDisplay") alloc] initWithDescriptor:d];
  CGVirtualDisplaySettings *s = [NSClassFromString(@"CGVirtualDisplaySettings") new]; s.hiDPI = 1;
  Class M = NSClassFromString(@"CGVirtualDisplayMode"); s.modes = @[ [[M alloc] initWithWidth:1920 height:1200 refreshRate:60], [[M alloc] initWithWidth:3840 height:2400 refreshRate:60] ];
  printf("SCREEN made %d set %d id %u\n", v != nil, [v applySettings:s], v.displayID); fflush(stdout);
  [[NSRunLoop mainRunLoop] runUntilDate:[NSDate dateWithTimeIntervalSinceNow:2]];
  NSArray *all = CFBridgingRelease(CGDisplayCopyAllDisplayModes(v.displayID, (CFDictionaryRef)@{(id)kCGDisplayShowDuplicateLowResolutionModes: @YES}));
  CGDisplayModeRef best = NULL;
  for (id o in all) { CGDisplayModeRef m = (__bridge CGDisplayModeRef)o; size_t w = CGDisplayModeGetWidth(m), p = CGDisplayModeGetPixelWidth(m); printf("SCREEN mode %zu x %zu, %zu\n", w, CGDisplayModeGetHeight(m), p); if (p == 2 * w && w >= 1280 && (!best || w > CGDisplayModeGetWidth(best))) best = m; }
  CGDisplayConfigRef c; CGBeginDisplayConfiguration(&c);
  if (best) CGConfigureDisplayWithDisplayMode(c, v.displayID, best, NULL);
  CGDirectDisplayID old = CGMainDisplayID(); CGConfigureDisplayOrigin(c, v.displayID, 0, 0); CGConfigureDisplayOrigin(c, old, 3000, 0);
  printf("SCREEN done %d, main %u, factor %zu\n", CGCompleteDisplayConfiguration(c, kCGConfigureForSession), CGMainDisplayID(), best ? CGDisplayModeGetPixelWidth(best) / CGDisplayModeGetWidth(best) : 0); fflush(stdout);
  [[NSRunLoop mainRunLoop] runUntilDate:[NSDate dateWithTimeIntervalSinceNow:1500]];
} return 0; }
