//go:build !linux && !darwin && !windows

package guard

import "context"

func blocked(error) bool                                    { return false }
func signer(context.Context, string, Kind) (Signed, string) { return Unknown, "" }
func refused(context.Context, string, Kind) bool            { return false }
func originOf(string) Origin                                { return Origin{} }
