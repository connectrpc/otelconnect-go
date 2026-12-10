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

// grpcDurationBuckets are the duration buckets the gRPC semantic conventions
// recommend in place of the general RPC buckets.
var grpcDurationBuckets = []float64{ //nolint:gochecknoglobals
	0, 0.00001, 0.00005, 0.0001, 0.0003, 0.0006, 0.0008,
	0.001, 0.002, 0.003, 0.004, 0.005, 0.006, 0.008, 0.01,
	0.013, 0.016, 0.02, 0.025, 0.03, 0.04, 0.05, 0.065,
	0.08, 0.1, 0.13, 0.16, 0.2, 0.25, 0.3, 0.4, 0.5,
	0.65, 0.8, 1, 2, 5, 10, 20, 50, 100,
}

// createInstruments creates the metrics for the interceptor. rpcconv applies
// the general RPC buckets first, so the gRPC buckets and the caller's options
// override them.
func createInstruments(meter metric.Meter, side string, system RPCSystem, options []metric.Float64HistogramOption) (instruments, error) {
	if system == GRPCSystem {
		options = append([]metric.Float64HistogramOption{
			metric.WithExplicitBucketBoundaries(grpcDurationBuckets...),
		}, options...)
	}
	var duration metric.Float64Histogram
	switch side {
	case serverKey:
		inst, err := rpcconv.NewServerCallDuration(meter, options...)
		if err != nil {
			return instruments{}, err
		}
		duration = inst.Inst()
	case clientKey:
		inst, err := rpcconv.NewClientCallDuration(meter, options...)
		if err != nil {
			return instruments{}, err
		}
		duration = inst.Inst()
	default:
		return instruments{}, fmt.Errorf("unknown interceptor side %q", side)
	}
	return instruments{duration: duration}, nil
}
