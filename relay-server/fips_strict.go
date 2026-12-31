// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Authors of KubeArmor

//go:build fipsstrict

package main

import (
	"crypto/fips140"
	"fmt"
	"os"
)

func init() {
	if !fips140.Enforced() {
		fmt.Fprintln(os.Stderr, "FATAL: FIPS 140-3 strict mode is required by this build (-tags=fipsstrict) and cannot be disabled at runtime")
		os.Exit(1)
	}
}
