package checkout

func Handle() {
	if flags.IsEnabled("new-checkout") {
		newCheckoutFlow()
	} else {
		oldCheckoutFlow()
	}

	if legacyFlags.IsEnabled("legacy-cart") {
		legacyCartFlow()
	}

	if flags.IsEnabled("dark-mode") {
		renderDark()
	} else {
		renderLight()
	}

	if flags.IsEnabled("deleted-from-platform") {
		ghostFlow()
	}
}
