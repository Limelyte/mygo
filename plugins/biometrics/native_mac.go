//go:build darwin && !ios

package biometrics

import (
	"context"
	"errors"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

// macOS: LAContext of LocalAuthentication, loaded with purego, with the
// policy that asks for Touch ID (or a paired Apple Watch) and falls back to
// the login password.

const (
	policyBiometrics  = 1 // LAPolicyDeviceOwnerAuthenticationWithBiometrics
	policyDeviceOwner = 2 // LAPolicyDeviceOwnerAuthentication

	// LAError codes.
	laFailed       = -1
	laUserCancel   = -2
	laSystemCancel = -4
	laAppCancel    = -9
)

var loaded = sync.OnceValue(func() bool {
	_, err := purego.Dlopen("/System/Library/Frameworks/LocalAuthentication.framework/LocalAuthentication",
		purego.RTLD_GLOBAL|purego.RTLD_NOW)
	return err == nil && objc.GetClass("LAContext") != 0
})

var (
	selNew      = objc.RegisterName("new")
	selAlloc    = objc.RegisterName("alloc")
	selRelease  = objc.RegisterName("release")
	selCan      = objc.RegisterName("canEvaluatePolicy:error:")
	selEvaluate = objc.RegisterName("evaluatePolicy:localizedReason:reply:")
	selInvalid  = objc.RegisterName("invalidate")
	selBiometry = objc.RegisterName("biometryType")
	selInitUTF8 = objc.RegisterName("initWithUTF8String:")
	selCode     = objc.RegisterName("code")
	selDesc     = objc.RegisterName("localizedDescription")
	selUTF8     = objc.RegisterName("UTF8String")
)

func newContext() objc.ID {
	if !loaded() {
		return 0
	}
	return objc.ID(objc.GetClass("LAContext")).Send(selNew)
}

func can(ctx objc.ID, policy int) bool {
	var nserr objc.ID
	return objc.Send[bool](ctx, selCan, policy, unsafe.Pointer(&nserr))
}

func available(context.Context) (Kind, error) {
	ctx := newContext()
	if ctx == 0 {
		return None, errors.ErrUnsupported
	}
	defer ctx.Send(selRelease)
	return kindOf(can(ctx, policyDeviceOwner), can(ctx, policyBiometrics), objc.Send[int](ctx, selBiometry)), nil
}

// kindOf is what the Mac confirms its owner with: Touch ID when it is
// set up (LABiometryType 1 Touch ID, 2 Face ID, 4 Optic ID), else the
// login password.
func kindOf(owner, biometrics bool, biometry int) Kind {
	switch {
	case !owner:
		return None
	case !biometrics:
		return DeviceCode
	case biometry == 1:
		return TouchID
	case biometry == 2:
		return FaceID
	case biometry == 4:
		return Iris
	}
	return Biometric
}

func authenticate(c context.Context, reason string) error {
	ctx := newContext()
	if ctx == 0 {
		return errors.ErrUnsupported
	}
	defer ctx.Send(selRelease)
	if !can(ctx, policyDeviceOwner) {
		return errors.ErrUnsupported
	}
	text := append([]byte(reason), 0)
	str := objc.ID(objc.GetClass("NSString")).Send(selAlloc).Send(selInitUTF8, unsafe.Pointer(&text[0]))
	defer str.Send(selRelease)
	type answer struct {
		ok   bool
		code int
		desc string
	}
	done := make(chan answer, 1)
	// The reply comes on a queue of the framework's; the block may still
	// come after a canceled wait, so the channel has room and it is kept.
	block := objc.NewBlock(func(_ objc.Block, ok bool, nserr objc.ID) {
		a := answer{ok: ok}
		if !ok && nserr != 0 {
			a.code = objc.Send[int](nserr, selCode)
			a.desc = goString(nserr.Send(selDesc))
		}
		select {
		case done <- a:
		default:
		}
	})
	ctx.Send(selEvaluate, policyDeviceOwner, str, block)
	select {
	case a := <-done:
		block.Release()
		return replyError(a.ok, a.code, a.desc)
	case <-c.Done():
		ctx.Send(selInvalid) // takes the prompt down
		return c.Err()
	}
}

// replyError is the reply's error: nil when confirmed.
func replyError(ok bool, code int, desc string) error {
	switch {
	case ok:
		return nil
	case code == laUserCancel || code == laSystemCancel || code == laAppCancel:
		return ErrCanceled
	case code == laFailed:
		return ErrFailed
	}
	if desc == "" {
		desc = "not confirmed"
	}
	return errors.New("biometrics: " + desc)
}

func goString(s objc.ID) string {
	if s == 0 {
		return ""
	}
	p := objc.Send[*byte](s, selUTF8)
	if p == nil {
		return ""
	}
	n := 0
	for *(*byte)(unsafe.Add(unsafe.Pointer(p), n)) != 0 {
		n++
	}
	return string(unsafe.Slice(p, n))
}
