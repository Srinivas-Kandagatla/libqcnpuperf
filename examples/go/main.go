/*
    Copyright (c) Qualcomm Technologies, Inc. and/or its subsidiaries.
    SPDX-License-Identifier: BSD-3-Clause
*/

package main

import (
	"fmt"
	"os"
	"os/signal"
	"time"
)

func main() {
	m := NewNPUMonitor()
	if m == nil {
		fmt.Fprintln(os.Stderr, "failed to open DSP session")
		os.Exit(1)
	}
	defer m.Close()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	fmt.Println("-------------- NPU0 (CDSP) Stats ---------------")
	for {
		select {
		case <-sig:
			return
		case <-ticker.C:
			s, ok := m.Sample()
			if !ok {
				fmt.Fprintln(os.Stderr, "qcom_dsp_get_prof_data failed")
				return
			}
			fmt.Printf("Q6 Utilization  : %.2f %%\n", s.Q6Utilization)
			fmt.Printf("Q6 Clock        : %d KHz\n", s.Q6ClockKHz)
			fmt.Printf("HVX Utilization : %.2f %%\n", s.HVXUtilization)
			fmt.Printf("HMX Utilization : %.2f %%\n", s.HMXUtilization)
			fmt.Println("-------------------------------------------------")
		}
	}
}
