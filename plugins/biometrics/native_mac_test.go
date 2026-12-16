//go:build darwin && !ios

package biometrics

import (
	"context"
	"errors"
	"testing"
)

func TestMacKinds(t *testing.T) {
	cases := []struct {
		owner, bio bool
		biometry   int
		want       Kind
	}{
		{false, false, 0, None},
		{true, false, 1, DeviceCode},
		{true, true, 1, TouchID},
		{true, true, 2, FaceID},
		{true, true, 4, Iris},
		{true, true, 0, Biometric},
	}
	for _, c := range cases {
		if got := kindOf(c.owner, c.bio, c.biometry); got != c.want {
			t.Errorf("%+v: %q", c, got)
		}
	}
	if replyError(true, 0, "") != nil || !errors.Is(replyError(false, laUserCancel, ""), ErrCanceled) ||
		!errors.Is(replyError(false, laSystemCancel, ""), ErrCanceled) || !errors.Is(replyError(false, laFailed, ""), ErrFailed) ||
		replyError(false, -6, "Biometry is not available").Error() != "biometrics: Biometry is not available" {
		t.Error("reply errors")
	}
}

// TestMacAvailable reads what this Mac has, without asking anyone.
func TestMacAvailable(t *testing.T) {
	k, err := Available(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("this Mac confirms its owner with %q", k)
}
