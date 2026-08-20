"""Example module with no drift -- docparity reports nothing here."""


def charge_card(amount, currency):
    """Charge a card.

    Args:
        amount (float): the amount to charge
        currency (str): the ISO 4217 currency code
    """
    return amount, currency


def refund(amount):
    """Refund an amount without a documented params section.

    docparity does not flag this: it never asks you to add
    documentation, only to fix documentation that already exists and
    has drifted from the real signature.
    """
    return amount
