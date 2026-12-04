package chromium

import (
	"os"

	"github.com/chromedp/chromedp"

	"github.com/mathcale/cs16-highlights/internal/modules/render/domain"
)

// gpuFlags are the ANGLE backends the capture can run on. --enable-unsafe-swiftshader stays on
// in every mode: since Chromium 139 the software renderer is only a fallback when it is
// allowed, and without it a missing GPU means no WebGL at all.
var gpuFlags = map[domain.GPUMode][]chromedp.ExecAllocatorOption{
	domain.GPUGLES: {
		chromedp.Flag("use-angle", "gles"),
		chromedp.Flag("use-gl", "angle"),
		chromedp.Flag("ignore-gpu-blocklist", true),
		chromedp.Flag("enable-unsafe-swiftshader", true),
	},
	domain.GPUVulkan: {
		chromedp.Flag("use-angle", "vulkan"),
		chromedp.Flag("use-gl", "angle"),
		chromedp.Flag("enable-features", "NetworkService,NetworkServiceInProcess,Vulkan"),
		chromedp.Flag("ignore-gpu-blocklist", true),
		chromedp.Flag("enable-gpu-rasterization", true),
		chromedp.Flag("enable-unsafe-swiftshader", true),
	},
	domain.GPUSwiftShader: {
		chromedp.Flag("use-angle", "swiftshader"),
		chromedp.Flag("use-gl", "angle"),
		chromedp.Flag("enable-unsafe-swiftshader", true),
	},
}

// attempts lists the GPU modes to try in order: auto goes to the GPU first and to SwiftShader
// when that gives no WebGL.
func attempts(mode domain.GPUMode) []domain.GPUMode {
	switch mode {
	case domain.GPUGLES, domain.GPUVulkan, domain.GPUSwiftShader:
		return []domain.GPUMode{mode}
	default:
		return []domain.GPUMode{domain.GPUGLES, domain.GPUSwiftShader}
	}
}

// allocatorOptions builds the Chromium command line. A sandbox cannot start for root, which is
// what a container usually runs as, so it is turned off there.
func allocatorOptions(path string, mode domain.GPUMode, out domain.Output, noSandbox bool,
) []chromedp.ExecAllocatorOption {
	opts := append([]chromedp.ExecAllocatorOption{}, chromedp.DefaultExecAllocatorOptions[:]...)
	opts = append(opts,
		chromedp.ExecPath(path),
		chromedp.WindowSize(out.Width, out.Height),
		chromedp.Flag("autoplay-policy", "no-user-gesture-required"),
	)
	if noSandbox {
		opts = append(opts, chromedp.NoSandbox)
	}
	return append(opts, gpuFlags[mode]...)
}

// NoSandboxEnv turns the Chromium sandbox off for a non-root user, for containers that lack the
// user namespaces it needs.
const NoSandboxEnv = "CS16HL_NO_SANDBOX"

func skipSandbox() bool { return os.Geteuid() == 0 || os.Getenv(NoSandboxEnv) != "" }
