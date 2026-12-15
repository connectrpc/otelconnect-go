// Copyright 2022-2025 The Connect Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package otelconnect

import (
	"fmt"

	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/semconv/v1.45.0/rpcconv"
)

const (
	serverKey = "server"
	clientKey = "client"
)

type instruments struct {
	duration metric.Float64Histogram
}

// createInstruments creates the metrics for the interceptor. rpcconv applies
// the semconv buckets first, so the caller's options override them.
func createInstruments(meter metric.Meter, side string, options []metric.Float64HistogramOption) (instruments, error) {
	switch side {
	case serverKey:
		inst, err := rpcconv.NewServerCallDuration(meter, options...)
		return instruments{duration: inst.Inst()}, err
	case clientKey:
		inst, err := rpcconv.NewClientCallDuration(meter, options...)
		return instruments{duration: inst.Inst()}, err
	default:
		return instruments{}, fmt.Errorf("unknown interceptor side %q", side)
	}
}
