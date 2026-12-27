-- specscore:formalizes feature/iron-world#req:iron
inductive Kind where | city | recruit | other
inductive Decision where | allowed | short | spent
  deriving DecidableEq

def needsIron : Kind → Bool
  | .city | .recruit => true
  | .other => false

def cost (k : Kind) : Nat := if needsIron k then 1 else 0

def step (k : Kind) (funded ready : Bool) : Decision :=
  if !ready then .spent
  else if funded || !needsIron k then .allowed else .short

def nextSlot (k : Kind) (funded ready : Bool) : Bool :=
  ready && step k funded ready != .allowed

theorem success (k : Kind) (f s : Bool) :
    step k f s = .allowed ↔ s ∧ (f ∨ ¬needsIron k) := by
  cases k <;> cases f <;> cases s <;> simp [step, needsIron]

theorem rejection (k : Kind) (f s : Bool) :
    step k f s ≠ .allowed → nextSlot k f s = s := by
  cases k <;> cases f <;> cases s <;> simp [nextSlot, step, needsIron]

theorem once (k : Kind) (f s : Bool) :
    step k f s = .allowed → step k f (nextSlot k f s) = .spent := by
  cases k <;> cases f <;> cases s <;> simp [nextSlot, step, needsIron]

#print axioms success
#print axioms rejection
#print axioms once

def kind : Kind → String
  | .city => "city" | .recruit => "recruit" | .other => "other"

def decision : Decision → String
  | .allowed => "allowed" | .short => "short" | .spent => "spent"

def slot (openSlot : Bool) : String := if openSlot then "ready" else "spent"

def ironTiles (placed : Bool) : List Nat :=
  if placed then [9] else [3,6,12,15]

theorem placedCentreOnly (tile : Nat) :
    tile ∈ ironTiles true ↔ tile = 9 := by simp [ironTiles]

def main (args : List String) : IO Unit := do
  let kinds := [Kind.city, Kind.recruit, Kind.other]
  if args == ["setup"] || args == ["placed"] then
    IO.println ((ironTiles (args == ["placed"])).map fun i => [i, 3])
    IO.println (kinds.map cost)
    for count in [2,3,4] do
      IO.println (List.replicate count (1 : Nat))
    return
  for k in kinds do
    for f in [true, false] do
      let facts := kind k ++ (if f then " funded" else " short")
      for s in [true, false] do
        let d := step k f s
        let event := if d == .allowed then "|iron-world#req:iron iron.allowed " ++ facts else ""
        IO.println s!"{facts} {slot s}|{decision d}|{slot (nextSlot k f s)}{event}"
