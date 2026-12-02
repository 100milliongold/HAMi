/*
 * Copyright (c) 2026, HAMi.  All rights reserved.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package nvidia

import (
	"strings"

	corev1 "k8s.io/api/core/v1"
)

const (
	// VulkanEnableAnno opts a pod into the HAMi Vulkan layer.
	VulkanEnableAnno = "hami.io/vulkan"
	// NvidiaDriverCapsEnvVar selects which NVIDIA driver libraries the
	// container toolkit mounts. Vulkan needs "graphics".
	NvidiaDriverCapsEnvVar = "NVIDIA_DRIVER_CAPABILITIES"
	// HamiVulkanEnvVar matches the enable_environment key of the HAMi Vulkan
	// implicit-layer manifest.
	HamiVulkanEnvVar = "HAMI_VULKAN_ENABLE"
)

// mergeGraphicsCap returns existing NVIDIA_DRIVER_CAPABILITIES tokens plus
// "graphics". A value that contains "all" or already contains "graphics" is
// returned unchanged, and an empty value becomes "compute,utility,graphics".
func mergeGraphicsCap(existing string) string {
	cleaned := make([]string, 0)
	seen := make(map[string]struct{})
	for _, t := range strings.Split(existing, ",") {
		t = strings.TrimSpace(t)
		if t == "" {
			continue
		}
		if t == "all" {
			return existing
		}
		if _, ok := seen[t]; ok {
			continue
		}
		seen[t] = struct{}{}
		cleaned = append(cleaned, t)
	}
	if len(cleaned) == 0 {
		return "compute,utility,graphics"
	}
	if _, ok := seen["graphics"]; ok {
		return existing
	}
	return strings.Join(append(cleaned, "graphics"), ",")
}

// applyVulkanAnnotation adds "graphics" to NVIDIA_DRIVER_CAPABILITIES and sets
// HAMI_VULKAN_ENABLE=1 when the pod carries hami.io/vulkan: "true". Other pods
// are left unchanged.
func applyVulkanAnnotation(ctr *corev1.Container, pod *corev1.Pod) {
	if pod == nil || pod.Annotations[VulkanEnableAnno] != "true" {
		return
	}
	capsIdx := -1
	hasEnable := false
	for i, e := range ctr.Env {
		switch e.Name {
		case NvidiaDriverCapsEnvVar:
			capsIdx = i
		case HamiVulkanEnvVar:
			hasEnable = true
		}
	}
	if capsIdx >= 0 {
		ctr.Env[capsIdx].Value = mergeGraphicsCap(ctr.Env[capsIdx].Value)
	} else {
		ctr.Env = append(ctr.Env, corev1.EnvVar{Name: NvidiaDriverCapsEnvVar, Value: mergeGraphicsCap("")})
	}
	if !hasEnable {
		ctr.Env = append(ctr.Env, corev1.EnvVar{Name: HamiVulkanEnvVar, Value: "1"})
	}
}
