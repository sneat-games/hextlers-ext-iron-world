# specscore:implements feature/iron-world#req:iron
IRON = 3
COST = {"city": 1, "recruit": 1}

def propose(kind, funds):
    if kind in COST and funds == "short":
        return "short"
    return "allowed"

def setup(s):
    # Standard owns the resource vectors, production numbers and debits.
    for kind, amount in COST.items():
        s["cost"][kind][IRON] = amount
    for seat in range(1, len(s["bank"])):
        s["bank"][seat][IRON] = 1
    if "opening" in s:
        return {9: IRON}
    return {i: IRON for i in [3, 6, 12, 15]}

def produce(s, i):
    # Standard already credits adjacent owners. Farm owns its own bonus.
    pass

def offers(s):
    return []

def permit(s, m):
    kind = m[0] if m[0] in COST else "other"
    available = s["bank"][s["p"]][IRON]
    funds = "funded" if available >= COST.get(kind, 0) else "short"
    return propose(kind, funds) == "allowed"

def apply(s, m):
    pass
