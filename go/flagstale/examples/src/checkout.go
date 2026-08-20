//go:build ignore

package checkout

// This file is a worked example of the three v0.1 findings flagstale
// produces when scanned against examples/flags.json.

func Handle() {
	// FS001: "new-checkout" is fully_rolled_out — the if-branch is always
	// taken now, so the else-branch below is dead code.
	if flags.IsEnabled("new-checkout") {
		newCheckoutFlow()
	} else {
		oldCheckoutFlow()
	}

	// FS002: "legacy-cart" is killed — this entire if-branch is dead code.
	if legacyFlags.IsEnabled("legacy-cart") {
		legacyCartFlow()
	}

	// Clean: "dark-mode" is still active (gradual rollout), no finding.
	if flags.IsEnabled("dark-mode") {
		renderDark()
	} else {
		renderLight()
	}

	// FS003 (warning): "removed-experiment" isn't in flags.json at all —
	// likely deleted from the platform, or a typo.
	if flags.IsEnabled("removed-experiment") {
		experimentFlow()
	}
}
