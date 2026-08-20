def render_cart(request):
    # FS002: "legacy-cart" is killed — this if-branch is dead code, and the
    # else-branch below is now unconditional.
    if is_enabled("legacy-cart"):
        return render_legacy_cart(request)
    else:
        return render_cart_v2(request)
