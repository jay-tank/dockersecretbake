function render() {
  if (ldClient.variation('new-checkout', false)) {
    renderNewCheckout();
  }
}
