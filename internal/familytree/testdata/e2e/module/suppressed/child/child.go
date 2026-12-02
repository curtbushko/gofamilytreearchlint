package child

//familytree:ignore FTA007 -- Separate contracts intentionally share this name.
type Connection interface{ Connect() }

//familytree:ignore UNKNOWN -- Unknown rule.
type Unknown interface{ X() }

//familytree:ignore FTA007
type Malformed interface{ Y() }

//familytree:ignore FTA007 -- No duplicate exists here.
type Unused interface{ Z() }
