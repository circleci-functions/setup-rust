package main

import (
	"context"
	"testing"

	"gotest.tools/v3/assert"
	"gotest.tools/v3/assert/cmp"

	"github.com/circleci-functions/toolkit/functionyaml"
	"github.com/circleci-functions/toolkit/sdk/sdktest"

	"github.com/circleci-functions/setup-rust/toolchain"
)

func TestSetOutputs(t *testing.T) {
	cases := []struct {
		name string
		info toolchain.Info
		want map[string]any
	}{
		{
			name: "installed",
			info: toolchain.Info{Name: "stable-x86_64-unknown-linux-gnu", Version: "1.83.0", Path: "/home/circleci/.rustup/toolchains/stable-x86_64-unknown-linux-gnu"},
			want: map[string]any{
				"version":   "1.83.0",
				"path":      "/home/circleci/.rustup/toolchains/stable-x86_64-unknown-linux-gnu",
				"toolchain": "stable-x86_64-unknown-linux-gnu",
			},
		},
		{
			name: "nothing to set",
			want: map[string]any{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := sdktest.NewServer(t)
			assert.NilError(t, setOutputs(context.Background(), srv.Client(), tc.info))
			assert.Check(t, cmp.DeepEqual(srv.Outputs(), tc.want))
		})
	}
}

func TestOutputsAreDeclared(t *testing.T) {
	srv := sdktest.NewServer(t)
	info := toolchain.Info{Name: "stable", Version: "1.83.0", Path: "/tc"}
	assert.NilError(t, setOutputs(context.Background(), srv.Client(), info))

	declared := map[string]bool{}
	for _, o := range outputs {
		declared[o.Name] = true
	}
	for name := range srv.Outputs() {
		assert.Check(t, declared[name], "output %s is set but not declared", name)
	}
}

func TestOutputsAreValid(t *testing.T) {
	err := functionyaml.Validate(functionyaml.Descriptor{Name: "setup-rust", Outputs: outputs})
	assert.NilError(t, err)
}

func TestSetOutput_OutputsUnavailable(t *testing.T) {
	srv := sdktest.NewServer(t)
	srv.RefuseOutputs()

	err := setOutput(context.Background(), srv.Client(), outputs[0].Name, "value")
	assert.NilError(t, err)
	assert.Check(t, cmp.Len(srv.Outputs(), 0))
}
