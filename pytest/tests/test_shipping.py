from shop.shipping import shipping


def test_standard():
    assert shipping(2, False) == 9


def test_express_doubles():
    assert shipping(2, True) == 18


def test_members_pay_standard():
    assert shipping(2, False, member=True) == 9
