/*
    Copyright (c) Qualcomm Technologies, Inc. and/or its subsidiaries.
    SPDX-License-Identifier: BSD-3-Clause
*/

package main

/*
#cgo pkg-config: qcnpuperf
#include "qcom_dsp.h"
*/
import "C"

import (
	"log/slog"
	"sync"
)

// NPUMonitor holds an open DSP session and exposes NPU metrics.
type NPUMonitor struct {
	mu  sync.Mutex
	ctx *C.struct_qcom_dsp_ctx
}

// NPUSample holds all metrics from a single DSP query.
type NPUSample struct {
	Q6Utilization  float32
	Q6ClockKHz     uint
	HVXUtilization float32
	HMXUtilization float32
}

// NewNPUMonitor opens a DSP session and returns a monitor.
// Returns nil if the DSP cannot be opened.
func NewNPUMonitor() *NPUMonitor {
	ctx := C.qcom_dsp_open(C.DSP_NPU0)
	if ctx == nil {
		slog.Error("npuperf: qcom_dsp_open failed")
		return nil
	}
	return &NPUMonitor{ctx: ctx}
}

// Close releases the DSP session.
func (m *NPUMonitor) Close() {
	if m != nil {
		C.qcom_dsp_close(m.ctx)
	}
}

// Sample queries the DSP and returns all NPU metrics.
func (m *NPUMonitor) Sample() (NPUSample, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	var n C.int
	data := C.qcom_dsp_get_prof_data(m.ctx, &n)
	if data == nil || n <= 0 {
		return NPUSample{}, false
	}
	return NPUSample{
		Q6Utilization:  float32(C.qcom_dsp_prof_get_q6_utilization(data)),
		Q6ClockKHz:     uint(C.qcom_dsp_prof_get_q6_clock(data)),
		HVXUtilization: float32(C.qcom_dsp_prof_get_hvx_utilization(data)),
		HMXUtilization: float32(C.qcom_dsp_prof_get_hmx_utilization(data)),
	}, true
}
