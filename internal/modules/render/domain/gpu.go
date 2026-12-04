package domain

import "fmt"

// GPUMode picks how headless Chromium renders WebGL. Auto tries the GPU through GLES and falls
// back to SwiftShader (software) when that gives no WebGL.
type GPUMode string

const (
	GPUAuto        GPUMode = "auto"
	GPUGLES        GPUMode = "gles"
	GPUVulkan      GPUMode = "vulkan"
	GPUSwiftShader GPUMode = "swiftshader"
)

func ParseGPUMode(s string) (GPUMode, error) {
	switch m := GPUMode(s); m {
	case "":
		return GPUAuto, nil
	case GPUAuto, GPUGLES, GPUVulkan, GPUSwiftShader:
		return m, nil
	}
	return "", fmt.Errorf("%w: %q (want auto, gles, vulkan or swiftshader)", ErrInvalidGPUMode, s)
}
