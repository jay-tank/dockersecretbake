"""Example module with docstring/signature drift for docparity to catch."""


def charge_card(amount, currency):
    """Charge a card.

    Args:
        amount (float): the amount to charge
        card_token (str): the card token to charge

    A parameter was renamed from ``card_token`` to ``currency`` in the
    signature, but the docstring was never updated. docparity reports:

    - stale: 'card_token' is documented but no longer a real parameter
    - missing: 'currency' is a real parameter but is not documented
    """
    return amount, currency


def refund(amount):
    """Refund an amount.

    Args:
        amount (float): the amount to refund
    """
    return amount
