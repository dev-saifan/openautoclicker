//go:build darwin

package main

/*
#cgo LDFLAGS: -framework CoreGraphics -framework CoreFoundation
#include <CoreGraphics/CoreGraphics.h>

static void post_mouse_click(int btn) {
    CGPoint pos = {0, 0};
    CGEventRef locEvent = CGEventCreate(NULL);
    if (locEvent != NULL) {
        pos = CGEventGetLocation(locEvent);
        CFRelease(locEvent);
    }

    CGEventType downType = kCGEventLeftMouseDown;
    CGEventType upType = kCGEventLeftMouseUp;
    CGMouseButton cgBtn = kCGMouseButtonLeft;

    if (btn == 1) {
        downType = kCGEventRightMouseDown;
        upType = kCGEventRightMouseUp;
        cgBtn = kCGMouseButtonRight;
    } else if (btn == 2) {
        downType = kCGEventOtherMouseDown;
        upType = kCGEventOtherMouseUp;
        cgBtn = kCGMouseButtonCenter;
    }

    CGEventRef downEv = CGEventCreateMouseEvent(NULL, downType, pos, cgBtn);
    CGEventRef upEv = CGEventCreateMouseEvent(NULL, upType, pos, cgBtn);

    if (downEv != NULL) {
        CGEventPost(kCGHIDEventTap, downEv);
        CFRelease(downEv);
    }
    if (upEv != NULL) {
        CGEventPost(kCGHIDEventTap, upEv);
        CFRelease(upEv);
    }
}
*/
import "C"

func sendClick(button string) error {
	var btnCode C.int
	switch button {
	case "Right":
		btnCode = 1
	case "Middle":
		btnCode = 2
	default:
		btnCode = 0
	}

	C.post_mouse_click(btnCode)
	return nil
}
