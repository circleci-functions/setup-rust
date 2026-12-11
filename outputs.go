package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/circleci-functions/toolkit/functionyaml"
	"github.com/circleci-functions/toolkit/sdk"

	"github.com/circleci-functions/setup-rust/toolchain"
)

// outputs are the values setup-rust hands to later steps in the job, read with
// ${{ steps.<id>.outputs.<name> }}.
var outputs = []functionyaml.Output{
	{Name: "version", Type: "string", Description: "Exact rustc version of the installed toolchain, such as 1.83.0, whatever toolchain was asked for."},
	{Name: "path", Type: "string", Description: "Root directory of the installed toolchain, the rustup toolchain directory holding bin/rustc."},
	{Name: "toolchain", Type: "string", Description: "Full name of the installed toolchain as rustup resolved it, such as stable-x86_64-unknown-linux-gnu."},
}

// setOutputs sets the outputs that describe the installed toolchain. A run
// outside a job is not an error.
func setOutputs(ctx context.Context, client *sdk.Client, info toolchain.Info) error {
	for _, o := range []struct{ name, value string }{
		{"version", info.Version},
		{"path", info.Path},
		{"toolchain", info.Name},
	} {
		if o.value == "" {
			continue
		}
		if err := setOutput(ctx, client, o.name, o.value); err != nil {
			return err
		}
	}
	return nil
}

func setOutput(ctx context.Context, client *sdk.Client, name string, value any) error {
	err := client.SetOutput(ctx, name, value)
	if err != nil && !errors.Is(err, sdk.ErrNoServer) && !errors.Is(err, sdk.ErrOutputsUnavailable) {
		return fmt.Errorf("set output %s: %w", name, err)
	}
	return nil
}
