//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

const (
	inputMouse       uint32 = 0
	mouseEventLeft   uint32 = 0x0002
	mouseEventLeftUp uint32 = 0x0004
	mouseEventRight  uint32 = 0x0008
	mouseEventRightU uint32 = 0x0010
	mouseEventMiddle uint32 = 0x0020
	mouseEventMidUp  uint32 = 0x0040
)

type mouseInput struct {
	dx          int32
	dy          int32
	mouseData   uint32
	dwFlags     uint32
	time        uint32
	dwExtraInfo uintptr
}

type winInput struct {
	inputType uint32
	_pad      uint32
	mi        mouseInput
}

var (
	user32          = syscall.NewLazyDLL("user32.dll")
	procSendInput   = user32.NewProc("SendInput")
	sizeOfWinInput  = unsafe.Sizeof(winInput{})
)

func sendClick(button string) error {
	var downFlag, upFlag uint32
	switch button {
	case "Right":
		downFlag = mouseEventRight
		upFlag = mouseEventRightU
	case "Middle":
		downFlag = mouseEventMiddle
		upFlag = mouseEventMidUp
	default:
		downFlag = mouseEventLeft
		upFlag = mouseEventLeftUp
	}

	events := [2]winInput{
		{inputType: inputMouse, mi: mouseInput{dwFlags: downFlag}},
		{inputType: inputMouse, mi: mouseInput{dwFlags: upFlag}},
	}

	ret, _, err := procSendInput.Call(
		uintptr(len(events)),
		uintptr(unsafe.Pointer(&events[0])),
		sizeOfWinInput,
	)
	if ret == 0 {
		return err
	}
	return nil
}