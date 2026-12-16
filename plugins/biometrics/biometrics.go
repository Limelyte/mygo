// Package biometrics confirms it is the device's owner with what the device
// has: Face ID or Touch ID on iOS (LocalAuthentication), and fingerprints or
// faces on Android 9 and later (BiometricPrompt), falling back to the device's
// passcode; Touch ID on macOS (LocalAuthentication too), falling back to the
// login password. Elsewhere its functions report errors.ErrUnsupported.
package biometrics

import (
	"context"
	"errors"
)

const pluginID = "biometrics"

// Kind is what the device confirms its owner with.
type Kind string

const (
	None       Kind = ""
	FaceID     Kind = "face"
	TouchID    Kind = "fingerprint"
	Iris       Kind = "iris"
	DeviceCode Kind = "passcode"
	Biometric  Kind = "biometric"
)

// ErrCanceled is what Authenticate fails with as the user goes back.
var ErrCanceled = errors.New("biometrics: canceled")

// ErrFailed is what Authenticate fails with as the device didn't recognize
// the user.
var ErrFailed = errors.New("biometrics: not recognized")

// Available tells what the device can confirm its owner with now, None when
// nothing, as without a passcode set.
func Available(ctx context.Context) (Kind, error) { return available(ctx) }

// Authenticate asks the user to confirm it's them, saying reason. It returns
// nil once they did. Call it off the main goroutine, as it waits for the user.
func Authenticate(ctx context.Context, reason string) error { return authenticate(ctx, reason) }
