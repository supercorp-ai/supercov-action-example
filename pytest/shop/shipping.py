def shipping(weight, express, member=False):
    if weight <= 0:
        raise ValueError("weight must be positive")
    if weight >= 50:
        return 40
    cost = 5 + weight * 2
    if express:
        cost *= 2
    if member and express:
        cost -= 3
    return cost
