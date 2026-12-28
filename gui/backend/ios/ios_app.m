#import <UIKit/UIKit.h>
#import <Metal/Metal.h>
#import <QuartzCore/CAMetalLayer.h>
#include "ios_app.h"

// ─── GoGuiView ───────────────────────────────────────────────

// GoGuiView is also the text-input responder (issue #806). UIKit sends
// typed text to insertText:, Backspace to deleteBackward and hardware
// keys to pressesBegan:. It is first responder only while a text field
// holds focus in Go (editActive), so a tap elsewhere never opens a
// keyboard.
//
// It adopts UIKeyInput, not UITextInput: Go keeps the text, and UIKit
// sees none of it. So there is no marked text (CJK conversion), and
// autocorrect and the other text services are turned off: they would
// rewrite text they cannot see.

@interface GoGuiView : UIView <UIKeyInput>
@property (nonatomic, assign) BOOL editActive;
// UITextInputTraits. UIKit reads these when the view becomes first
// responder.
@property (nonatomic) UIKeyboardType keyboardType;
@property (nonatomic, getter=isSecureTextEntry) BOOL secureTextEntry;
@property (nonatomic) UITextAutocorrectionType autocorrectionType;
@property (nonatomic) UITextAutocapitalizationType autocapitalizationType;
@property (nonatomic) UITextSpellCheckingType spellCheckingType;
@property (nonatomic) UITextSmartQuotesType smartQuotesType;
@property (nonatomic) UITextSmartDashesType smartDashesType;
@property (nonatomic) UITextSmartInsertDeleteType smartInsertDeleteType;
@property (nonatomic) UITextInlinePredictionType inlinePredictionType
    API_AVAILABLE(ios(17.0));
// Hardware key repeat. UIKit sends pressesBegan: once per press, so
// the view repeats a key Go took while it is held.
@property (nonatomic, strong) NSTimer *repeatTimer;
@property (nonatomic, assign) int repeatUsage;
@property (nonatomic, assign) int repeatFlags;
@property (nonatomic, assign) BOOL repeatEditing;
- (NSSet<UIPress *> *)takePresses:(NSSet<UIPress *> *)presses
                          editing:(BOOL)editing;
- (NSSet<UIPress *> *)releasePresses:(NSSet<UIPress *> *)presses;
@end

// Hardware key repeat timing, near the iOS text-field defaults.
static const NSTimeInterval kKeyRepeatDelay = 0.5;
static const NSTimeInterval kKeyRepeatInterval = 0.05;

@implementation GoGuiView {
    // Replaces the soft keyboard while it is hidden (HideSoftKeyboard,
    // KeyboardNone). An empty input view shows nothing, and the view
    // stays first responder, so a hardware keyboard still types.
    UIView *_inputView;
    // HID usages of the keys that are down and went to Go.
    NSMutableSet<NSNumber *> *_goKeys;
}

+ (Class)layerClass { return [CAMetalLayer class]; }

- (instancetype)initWithFrame:(CGRect)frame {
    self = [super initWithFrame:frame];
    if (self) {
        _autocorrectionType = UITextAutocorrectionTypeNo;
        _autocapitalizationType = UITextAutocapitalizationTypeNone;
        _spellCheckingType = UITextSpellCheckingTypeNo;
        _smartQuotesType = UITextSmartQuotesTypeNo;
        _smartDashesType = UITextSmartDashesTypeNo;
        _smartInsertDeleteType = UITextSmartInsertDeleteTypeNo;
        // With inline predictions on, a hardware keyboard typed one key
        // behind: UIKit held each key until the next press came.
        if (@available(iOS 17.0, *)) {
            _inlinePredictionType = UITextInlinePredictionTypeNo;
        }
        _goKeys = [NSMutableSet set];
    }
    return self;
}

- (UIView *)inputView { return _inputView; }

- (BOOL)canBecomeFirstResponder { return self.editActive; }

// ─── UIKeyInput ──────────────────────────────────────────────

// Always YES: UIKit cannot see Go's text, and NO would stop Backspace
// on a field Go knows is not empty.
- (BOOL)hasText { return YES; }

- (void)insertText:(NSString *)text {
    goIOSInsertText((char *)text.UTF8String);
}

- (void)deleteBackward {
    goIOSDeleteBackward();
}

// ─── Hardware keys ───────────────────────────────────────────
// Presses reach the first responder: this view while a text field is
// active (editing YES), else the view controller, which hands them here
// with editing NO. The controller is no UIKeyInput, so it opens no
// keyboard, and Tab, arrows and shortcuts still reach Go when a button
// or list holds focus.
//
// While editing, Go takes keys that type no text (arrows, Tab, Escape)
// and Command or Control chords. Every other press goes on to UIKit
// (super), which types it through insertText: or deleteBackward, so
// each character arrives once. With no text field, Go takes every key
// it maps.

- (void)pressesBegan:(NSSet<UIPress *> *)presses
           withEvent:(UIPressesEvent *)event {
    NSSet<UIPress *> *rest = [self takePresses:presses editing:YES];
    if (rest.count > 0) {
        [super pressesBegan:rest withEvent:event];
    }
}

- (void)pressesEnded:(NSSet<UIPress *> *)presses
           withEvent:(UIPressesEvent *)event {
    NSSet<UIPress *> *rest = [self releasePresses:presses];
    if (rest.count > 0) {
        [super pressesEnded:rest withEvent:event];
    }
}

- (void)pressesCancelled:(NSSet<UIPress *> *)presses
               withEvent:(UIPressesEvent *)event {
    NSSet<UIPress *> *rest = [self releasePresses:presses];
    if (rest.count > 0) {
        [super pressesCancelled:rest withEvent:event];
    }
}

// takePresses sends the presses Go takes to Go and returns the rest,
// for the caller to pass to super.
- (NSSet<UIPress *> *)takePresses:(NSSet<UIPress *> *)presses
                          editing:(BOOL)editing {
    NSMutableSet<UIPress *> *rest = [NSMutableSet set];
    for (UIPress *press in presses) {
        UIKey *key = press.key;
        if (key && goIOSKey((int)key.keyCode, (int)key.modifierFlags,
                            1, 0, editing)) {
            [_goKeys addObject:@(key.keyCode)];
            [self startRepeat:(int)key.keyCode
                        flags:(int)key.modifierFlags
                      editing:editing];
        } else {
            [rest addObject:press];
        }
    }
    return rest;
}

// releasePresses sends the key-up of each key whose press Go took and
// returns the rest. A key goes up where it went down: the modifiers can
// differ by now (Cmd lifted before C), and the first responder can have
// changed, so neither decides. Go never sees a key stuck down.
- (NSSet<UIPress *> *)releasePresses:(NSSet<UIPress *> *)presses {
    NSMutableSet<UIPress *> *rest = [NSMutableSet set];
    for (UIPress *press in presses) {
        UIKey *key = press.key;
        if (key && (int)key.keyCode == self.repeatUsage) {
            [self stopRepeat];
        }
        if (key && [_goKeys containsObject:@(key.keyCode)]) {
            [_goKeys removeObject:@(key.keyCode)];
            goIOSKey((int)key.keyCode, (int)key.modifierFlags, 0, 0, 0);
        } else {
            [rest addObject:press];
        }
    }
    return rest;
}

- (void)startRepeat:(int)usage flags:(int)flags editing:(BOOL)editing {
    [self stopRepeat];
    self.repeatUsage = usage;
    self.repeatFlags = flags;
    self.repeatEditing = editing;
    // A weak self: the run loop keeps the timer, and the timer must not
    // keep the view.
    __weak GoGuiView *weakSelf = self;
    self.repeatTimer = [NSTimer
        scheduledTimerWithTimeInterval:kKeyRepeatDelay
                               repeats:NO
                                 block:^(NSTimer *t) {
        GoGuiView *s = weakSelf;
        if (!s) return;
        s.repeatTimer = [NSTimer
            scheduledTimerWithTimeInterval:kKeyRepeatInterval
                                   repeats:YES
                                     block:^(NSTimer *t2) {
            GoGuiView *s2 = weakSelf;
            if (!s2) {
                [t2 invalidate];
                return;
            }
            goIOSKey(s2.repeatUsage, s2.repeatFlags, 1, 1,
                     s2.repeatEditing);
        }];
    }];
}

- (void)stopRepeat {
    [self.repeatTimer invalidate];
    self.repeatTimer = nil;
    self.repeatUsage = 0;
}

// ─── Keyboard state from Go ──────────────────────────────────

// applyKeyboardActive puts the view in the state Go asked for.
//
// UIKit reads keyboardType and secureTextEntry only when the view
// becomes first responder, so a change of either while it is first
// responder resigns and becomes again. A change of only the input view
// (hide or show) needs just reloadInputViews.
- (void)applyKeyboardActive:(BOOL)active
                     hidden:(BOOL)hidden
                       type:(UIKeyboardType)type
                     secure:(BOOL)secure {
    if (!active) {
        self.editActive = NO;
        // The view controller takes over as first responder: the soft
        // keyboard goes down and hardware keys still reach Go. A held
        // key keeps repeating (Tab held walks from a field to a button).
        if (self.isFirstResponder) {
            [self.nextResponder becomeFirstResponder];
        }
        return;
    }
    self.editActive = YES;

    BOOL traitsChanged = self.keyboardType != type ||
                         self.secureTextEntry != secure;
    self.keyboardType = type;
    self.secureTextEntry = secure;

    BOOL wasHidden = _inputView != nil;
    if (hidden && !wasHidden) {
        _inputView = [[UIView alloc] initWithFrame:CGRectZero];
    } else if (!hidden && wasHidden) {
        _inputView = nil;
    }

    if (!self.isFirstResponder) {
        [self becomeFirstResponder];
    } else if (traitsChanged) {
        [self resignFirstResponder];
        [self becomeFirstResponder];
    } else if (hidden != wasHidden) {
        [self reloadInputViews];
    }
}

@end

// gGoGuiView is the Pattern A view. Weak: the view controller owns it.
static __weak GoGuiView *gGoGuiView;

void iosKeyboardQueueApply(void) {
    dispatch_async(dispatch_get_main_queue(), ^{
        int active = 0, hidden = 0, type = 0, secure = 0;
        // Take the state even with no view, so the next request can
        // queue a new block.
        goIOSKeyboardTake(&active, &hidden, &type, &secure);
        GoGuiView *v = gGoGuiView;
        if (!v) return;
        [v applyKeyboardActive:active != 0
                        hidden:hidden != 0
                          type:(UIKeyboardType)type
                        secure:secure != 0];
    });
}

// ─── GoGuiViewController ─────────────────────────────────────

// gWantFullscreen is the app's last fullscreen request. Main thread
// only: iosSetFullscreen sets it from a main-queue block.
static BOOL gWantFullscreen = NO;

@interface GoGuiViewController : UIViewController
@property (nonatomic, strong) CADisplayLink *displayLink;
@property (nonatomic, assign) BOOL started;
- (void)reportFullscreen;
@end

@implementation GoGuiViewController

- (void)loadView {
    GoGuiView *v = [[GoGuiView alloc] init];
    v.backgroundColor = [UIColor blackColor];
    v.multipleTouchEnabled = YES;
    self.view = v;
    gGoGuiView = v;
}

- (void)viewDidLayoutSubviews {
    [super viewDidLayoutSubviews];
    CGRect bounds = self.view.bounds;
    UIScreen *screen = self.view.window.screen;
    CGFloat scale = screen ? screen.scale : 2.0;

    CAMetalLayer *layer = (CAMetalLayer *)self.view.layer;
    layer.contentsScale = scale;
    layer.drawableSize = CGSizeMake(
        bounds.size.width * scale,
        bounds.size.height * scale);

    if (!self.started) {
        id<MTLDevice> device = MTLCreateSystemDefaultDevice();
        if (!device) return;

        layer.device = device;
        layer.pixelFormat = MTLPixelFormatBGRA8Unorm;
        layer.framebufferOnly = YES;

        // Seed the appearance before goIOSInit: it attaches the
        // native platform and runs OnInit, and both can query the
        // setting (FollowSystemAppearance). Seeded later, the
        // first query reads the zero value (light) on a dark
        // device, and nothing corrects it until a trait change.
        gIOSAppearanceDark = iosTraitDark(self.traitCollection);

        // iOS 17+ reports only the style trait, after the seed above
        // gives the compare its base value. The action form captures
        // no block and needs no token or teardown.
        if (@available(iOS 17.0, *)) {
            [self registerForTraitChanges:@[ UITraitUserInterfaceStyle.class ]
                               withAction:@selector(appearanceDidChange)];
        }

        void *layerPtr = (__bridge void *)layer;
        goIOSInit(layerPtr,
                  (int)bounds.size.width,
                  (int)bounds.size.height,
                  (float)scale);

        self.displayLink = [CADisplayLink
            displayLinkWithTarget:self
            selector:@selector(render:)];
        [self.displayLink addToRunLoop:[NSRunLoop mainRunLoop]
                               forMode:NSRunLoopCommonModes];

        [[NSNotificationCenter defaultCenter]
            addObserver:self
            selector:@selector(sceneDidEnterBackground:)
            name:UISceneDidEnterBackgroundNotification
            object:nil];
        [[NSNotificationCenter defaultCenter]
            addObserver:self
            selector:@selector(sceneWillEnterForeground:)
            name:UISceneWillEnterForegroundNotification
            object:nil];
        [[NSNotificationCenter defaultCenter]
            addObserver:self
            selector:@selector(keyboardWillChangeFrame:)
            name:UIKeyboardWillChangeFrameNotification
            object:nil];
        [[NSNotificationCenter defaultCenter]
            addObserver:self
            selector:@selector(keyboardWillHide:)
            name:UIKeyboardWillHideNotification
            object:nil];

        self.started = YES;
    } else {
        goIOSResize((int)bounds.size.width,
                    (int)bounds.size.height,
                    (float)scale);
    }
    [self reportSafeArea];
    [self reportFullscreen];
}

// ─── Safe area (issue #1171) ─────────────────────────────────
// Reported after every layout and on every change UIKit announces. Go
// ignores a repeat. On a notched iPhone hiding the status bar changes
// nothing here, and no callback fires.

- (void)viewSafeAreaInsetsDidChange {
    [super viewSafeAreaInsetsDidChange];
    [self reportSafeArea];
}

- (void)reportSafeArea {
    if (!self.started) {
        return;
    }
    UIEdgeInsets i = self.view.safeAreaInsets;
    goIOSSafeArea((float)i.top, (float)i.right,
                  (float)i.bottom, (float)i.left);
}

// ─── Fullscreen (issue #1171) ────────────────────────────────
// Fullscreen hides the status bar and lets the home indicator fade.
// Neither resizes the view, and a notched iPhone announces neither, so
// the state is worked out here: asked for, and the window fills the
// screen. A windowed iPad does not fill it; the layout pass after the
// window changes size reports again.
//
// The super calls keep what UIKit does by default: an iPhone in
// landscape hides the status bar whatever the app asks.

- (BOOL)prefersStatusBarHidden {
    return gWantFullscreen || [super prefersStatusBarHidden];
}

- (BOOL)prefersHomeIndicatorAutoHidden {
    return gWantFullscreen || [super prefersHomeIndicatorAutoHidden];
}

- (void)reportFullscreen {
    if (!self.started) {
        return;
    }
    UIWindow *win = self.view.window;
    UIScreen *screen = win.windowScene.screen;
    BOOL fills = win != nil && screen != nil &&
        CGSizeEqualToSize(win.bounds.size, screen.bounds.size);
    goIOSFullscreen(gWantFullscreen && fills);
}

- (void)render:(CADisplayLink *)link {
    goIOSRender();
}

// ─── First responder with no text field (issue #806) ────────
// The controller is first responder while no text field is active, so
// hardware keys reach Go (Tab, arrows, shortcuts on a focused button).
// It adopts no UIKeyInput, so no keyboard opens for it.

- (BOOL)canBecomeFirstResponder { return YES; }

- (void)viewDidAppear:(BOOL)animated {
    [super viewDidAppear:animated];
    GoGuiView *v = (GoGuiView *)self.view;
    if (!v.isFirstResponder) {
        [self becomeFirstResponder];
    }
}

- (void)pressesBegan:(NSSet<UIPress *> *)presses
           withEvent:(UIPressesEvent *)event {
    // While the view is first responder, these presses came up the
    // responder chain from it: Go passed on them so UIKit can type
    // them. Taking them here as keys would stop insertText:.
    if (self.view.isFirstResponder) {
        [super pressesBegan:presses withEvent:event];
        return;
    }
    NSSet<UIPress *> *rest =
        [(GoGuiView *)self.view takePresses:presses editing:NO];
    if (rest.count > 0) {
        [super pressesBegan:rest withEvent:event];
    }
}

- (void)pressesEnded:(NSSet<UIPress *> *)presses
           withEvent:(UIPressesEvent *)event {
    NSSet<UIPress *> *rest = [(GoGuiView *)self.view releasePresses:presses];
    if (rest.count > 0) {
        [super pressesEnded:rest withEvent:event];
    }
}

- (void)pressesCancelled:(NSSet<UIPress *> *)presses
               withEvent:(UIPressesEvent *)event {
    NSSet<UIPress *> *rest = [(GoGuiView *)self.view releasePresses:presses];
    if (rest.count > 0) {
        [super pressesCancelled:rest withEvent:event];
    }
}

// ─── Soft keyboard inset (issue #806) ────────────────────────
// Reports how much of the view's bottom the docked keyboard covers. A
// floating or undocked iPad keyboard does not reach the bottom edge and
// reports 0: it covers no fixed band an app could pad for.

- (void)keyboardWillChangeFrame:(NSNotification *)n {
    NSValue *v = n.userInfo[UIKeyboardFrameEndUserInfoKey];
    UIView *view = self.view;
    UIScreen *screen = view.window.screen;
    if (!v || !screen) {
        return;
    }
    // The end frame is in screen coordinates.
    CGRect kb = [view convertRect:v.CGRectValue
              fromCoordinateSpace:screen.coordinateSpace];
    CGRect bounds = view.bounds;
    CGFloat inset = 0;
    if (CGRectGetMaxY(kb) >= CGRectGetMaxY(bounds) - 1 &&
        CGRectIntersectsRect(kb, bounds)) {
        inset = CGRectGetMaxY(bounds) - CGRectGetMinY(kb);
    }
    goIOSSoftKeyboardInset((float)(inset > 0 ? inset : 0));
}

- (void)keyboardWillHide:(NSNotification *)n {
    goIOSSoftKeyboardInset(0);
}

// ─── Touch handling ──────────────────────────────────────────
// Each UITouch is dispatched individually with its pointer as
// identifier. The gesture recognizer in gui/gesture.go tracks
// multi-touch state across these per-finger events.

- (void)touchesBegan:(NSSet<UITouch *> *)touches
           withEvent:(UIEvent *)event {
    for (UITouch *touch in touches) {
        CGPoint loc = [touch locationInView:self.view];
        goIOSTouchEvent(IOS_TOUCH_BEGAN,
            (uintptr_t)touch,
            (float)loc.x, (float)loc.y);
    }
}

- (void)touchesMoved:(NSSet<UITouch *> *)touches
           withEvent:(UIEvent *)event {
    for (UITouch *touch in touches) {
        CGPoint loc = [touch locationInView:self.view];
        goIOSTouchEvent(IOS_TOUCH_MOVED,
            (uintptr_t)touch,
            (float)loc.x, (float)loc.y);
    }
}

- (void)touchesEnded:(NSSet<UITouch *> *)touches
           withEvent:(UIEvent *)event {
    for (UITouch *touch in touches) {
        CGPoint loc = [touch locationInView:self.view];
        goIOSTouchEvent(IOS_TOUCH_ENDED,
            (uintptr_t)touch,
            (float)loc.x, (float)loc.y);
    }
}

- (void)touchesCancelled:(NSSet<UITouch *> *)touches
               withEvent:(UIEvent *)event {
    for (UITouch *touch in touches) {
        CGPoint loc = [touch locationInView:self.view];
        goIOSTouchEvent(IOS_TOUCH_CANCELLED,
            (uintptr_t)touch,
            (float)loc.x, (float)loc.y);
    }
}

// Frames stop when the scene enters the background, and gui is told at
// the same moment (issue #1170). Not on deactivate: Control Center, the
// notification pull-down and a system alert deactivate the scene while
// the app stays on screen, and it must keep drawing there. Go is told
// before the link pauses, so the app's handler runs while the app may
// still use the GPU.
//
// The notifications come for every scene of the app, so each is checked
// against the scene this view is in. An external-display scene going to
// the background must not stop a window that is still on screen. A view
// in no window has no scene of its own and takes none of them: after
// sceneDidDisconnect another scene must not start the display link for
// a view nobody shows. The view is back in a window before its own
// scene's notification comes (scene:willConnectToSession: makes the
// window key and visible first).
- (BOOL)isOwnScene:(NSNotification *)n {
    UIScene *own = self.view.window.windowScene;
    return n.object == nil || n.object == own;
}

- (void)sceneDidEnterBackground:(NSNotification *)n {
    if (![self isOwnScene:n]) return;
    goIOSVisibility(0);
    self.displayLink.paused = YES;
}

- (void)sceneWillEnterForeground:(NSNotification *)n {
    if (![self isOwnScene:n]) return;
    self.displayLink.paused = NO;
    goIOSVisibility(1);
}

// ─── Appearance (issue #752) ────────────────────────────────
// The current setting, seeded at first layout before goIOSInit and
// refreshed on each light/dark change. Go reads it through iosAppearanceDark and
// learns of changes through goIOSAppearanceChanged.

static int gIOSAppearanceDark = 0;

static int iosTraitDark(UITraitCollection *traits) {
    return traits.userInterfaceStyle == UIUserInterfaceStyleDark;
}

int iosAppearanceDark(void) {
    return gIOSAppearanceDark;
}

// Reports only a real light/dark change: each report re-pins the theme
// and runs the app's OnSystemAppearance hook.
- (void)appearanceDidChange {
    int dark = iosTraitDark(self.traitCollection);
    if (dark == gIOSAppearanceDark) return;
    gIOSAppearanceDark = dark;
    goIOSAppearanceChanged(dark);
}

// iOS 15 and 16 have no trait registration, so they keep this override,
// which runs on every trait change. On 17+ the registration in
// viewDidLayoutSubviews reports instead. The pragma covers the override
// (-Wdeprecated-implementations) and the super call.
#pragma clang diagnostic push
#pragma clang diagnostic ignored "-Wdeprecated-declarations"
#pragma clang diagnostic ignored "-Wdeprecated-implementations"
- (void)traitCollectionDidChange:(UITraitCollection *)previous {
    [super traitCollectionDidChange:previous];
    if (@available(iOS 17.0, *)) return;
    [self appearanceDidChange];
}
#pragma clang diagnostic pop

- (void)dealloc {
    [[NSNotificationCenter defaultCenter] removeObserver:self];
    [self.displayLink invalidate];
}

@end

// ─── GoGuiSceneDelegate ──────────────────────────────────────
// The iOS 27 SDK refuses to launch an app without the scene life cycle
// (TN3187), so the window belongs to the scene.
//
// The controller outlives it. iOS can disconnect a scene in the
// background and connect a new one while the process lives on, and the
// controller owns the view, the Metal layer and the display link: a new
// one would start the backend a second time.

static GoGuiViewController *gRootController;

void iosSetFullscreen(int on) {
    dispatch_async(dispatch_get_main_queue(), ^{
        gWantFullscreen = on != 0;
        GoGuiViewController *c = gRootController;
        if (!c) return; // a Swift host owns its controller
        [c setNeedsStatusBarAppearanceUpdate];
        [c setNeedsUpdateOfHomeIndicatorAutoHidden];
        [c reportFullscreen];
    });
}

// The idle timer belongs to the app, not to a controller, so this works
// under a Swift host too. iOS ignores it while the app is in the
// background.
void iosSetKeepAwake(int on) {
    dispatch_async(dispatch_get_main_queue(), ^{
        [UIApplication sharedApplication].idleTimerDisabled = on != 0;
    });
}

@interface GoGuiSceneDelegate : UIResponder <UIWindowSceneDelegate>
@property (nonatomic, strong) UIWindow *window;
@end

@implementation GoGuiSceneDelegate

- (void)scene:(UIScene *)scene
    willConnectToSession:(UISceneSession *)session
                 options:(UISceneConnectionOptions *)options {
    if (![scene isKindOfClass:[UIWindowScene class]]) return;
    self.window = [[UIWindow alloc]
        initWithWindowScene:(UIWindowScene *)scene];
    if (gRootController == nil) {
        gRootController = [[GoGuiViewController alloc] init];
    }
    self.window.rootViewController = gRootController;
    [self.window makeKeyAndVisible];
}

- (void)sceneDidDisconnect:(UIScene *)scene {
    self.window.rootViewController = nil;
    self.window = nil;
}

@end

// ─── GoGuiAppDelegate ────────────────────────────────────────

@interface GoGuiAppDelegate : UIResponder <UIApplicationDelegate>
@end

@implementation GoGuiAppDelegate

- (BOOL)application:(UIApplication *)application
    didFinishLaunchingWithOptions:(NSDictionary *)opts {
    return YES;
}

// Only the app's own scene gets the go-gui window. The other role a
// phone or iPad offers is an external display: without a delegate there,
// the system keeps mirroring, and a second GoGuiViewController would
// start the backend twice. No configuration name: a name sends UIKit
// looking for it in Info.plist, and apps carry no scene manifest.
- (UISceneConfiguration *)application:(UIApplication *)application
    configurationForConnectingSceneSession:(UISceneSession *)session
                                   options:(UISceneConnectionOptions *)options {
    UISceneConfiguration *config = [[UISceneConfiguration alloc]
        initWithName:nil sessionRole:session.role];
    if ([session.role isEqualToString:UIWindowSceneSessionRoleApplication]) {
        config.delegateClass = [GoGuiSceneDelegate class];
    }
    return config;
}

@end

// ─── Entry Point ─────────────────────────────────────────────

void iosStartApp(void) {
    @autoreleasepool {
        char *argv[] = {""};
        UIApplicationMain(1, argv, nil,
            NSStringFromClass([GoGuiAppDelegate class]));
    }
}
