//go:build !darwin || ios

package biometrics

import (
	"context"

	"github.com/egoist/mygo"
)

// available and authenticate go to the phone's plugin (ios, android).
func available(ctx context.Context) (Kind, error) {
	var r struct {
		Kind string `json:"kind"`
	}
	err := mygo.Native(pluginID).Call(ctx, "available", nil, &r)
	return Kind(r.Kind), err
}

func authenticate(ctx context.Context, reason string) error {
	return classify(mygo.Native(pluginID).Call(ctx, "authenticate", map[string]string{"reason": reason}, nil))
}
