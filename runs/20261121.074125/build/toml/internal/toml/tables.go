package toml

// nodeKind says what a parser node holds.
type nodeKind uint8

const (
	// kindTable is a table, keyed by child name.
	kindTable nodeKind = iota
	// kindArray is an array of tables, built by [[name]] headers.
	kindArray
	// kindValue is a scalar leaf.
	kindValue
)

// origin records how a table came to exist. The redefinition rules depend on
// it: a [table] header may define a table only once, and only when the table
// was not created by dotted keys or defined by an earlier header.
type origin uint8

const (
	// originImplicit is a super-table created by a header path such as [x.y].
	// A later [x] header may still define it.
	originImplicit origin = iota
	// originHeader is a table defined by a [table] or [[array]] header.
	originHeader
	// originDotted is a table created by dotted keys in a key/value pair.
	originDotted
)

// node is a parser-side node of the document tree. It is converted to the
// public Table, Array, and Scalar model once the whole document is parsed.
type node struct {
	kind     nodeKind
	origin   origin
	children map[string]*node // kindTable: child name to node
	elems    []*node          // kindArray: the tables of the array, in order
	value    Value            // kindValue: the scalar leaf
}

func newTable(o origin) *node {
	return &node{kind: kindTable, origin: o, children: map[string]*node{}}
}

func newValue(v Value) *node {
	return &node{kind: kindValue, value: v}
}

// toValue converts the parser node tree to the public tagged model.
func (n *node) toValue() Value {
	switch n.kind {
	case kindArray:
		arr := make(Array, 0, len(n.elems))
		for _, e := range n.elems {
			arr = append(arr, e.toValue())
		}
		return arr
	case kindTable:
		t := make(Table, len(n.children))
		for k, c := range n.children {
			t[k] = c.toValue()
		}
		return t
	}
	return n.value
}

// insert stores value at the dotted key path, relative to the table cur.
// Missing intermediate tables are created as dotted tables. An intermediate
// that is not a dotted table, including one defined by a header, is an error,
// and so is a key that already exists.
func (p *parser) insert(cur *node, path []string, value Value) error {
	for _, part := range path[:len(path)-1] {
		child, ok := cur.children[part]
		if !ok {
			child = newTable(originDotted)
			cur.children[part] = child
		} else if child.kind != kindTable || child.origin != originDotted {
			return p.errorf("key %q is not a table created by dotted keys and cannot be extended", part)
		}
		cur = child
	}
	last := path[len(path)-1]
	if _, exists := cur.children[last]; exists {
		return p.errorf("key %q is already defined", last)
	}
	cur.children[last] = newValue(value)
	return nil
}

// headerStep moves from a parent to the child a header path passes through.
// A table is entered directly. An array of tables is entered at its most
// recently defined element, so a child can only be added under an element
// that exists. A value cannot be entered.
func (p *parser) headerStep(child *node, name string) (*node, error) {
	switch child.kind {
	case kindTable:
		return child, nil
	case kindArray:
		if len(child.elems) == 0 {
			return nil, p.errorf("array of tables %q has no element to extend", name)
		}
		return child.elems[len(child.elems)-1], nil
	}
	return nil, p.errorf("key %q is a value and cannot be extended by a table", name)
}

// parentOf walks the intermediate parts of a header path from root, creating
// implicit super-tables as needed. It returns the table that holds the last
// part of path.
func (p *parser) parentOf(root *node, path []string) (*node, error) {
	cur := root
	for _, part := range path[:len(path)-1] {
		child, ok := cur.children[part]
		if !ok {
			child = newTable(originImplicit)
			cur.children[part] = child
		}
		next, err := p.headerStep(child, part)
		if err != nil {
			return nil, err
		}
		cur = next
	}
	return cur, nil
}

// defineTable handles a [table] header. It returns the table that later
// key/value pairs fill.
func (p *parser) defineTable(root *node, path []string) (*node, error) {
	parent, err := p.parentOf(root, path)
	if err != nil {
		return nil, err
	}
	last := path[len(path)-1]
	child, ok := parent.children[last]
	if !ok {
		child = newTable(originHeader)
		parent.children[last] = child
		return child, nil
	}
	if child.kind != kindTable {
		return nil, p.errorf("table %q conflicts with an earlier definition of the same name", last)
	}
	if child.origin == originImplicit {
		child.origin = originHeader
		return child, nil
	}
	return nil, p.errorf("table %q is already defined", last)
}

// defineArrayElement handles a [[array]] header. It appends a new table to the
// array of tables named by the path and returns that table.
func (p *parser) defineArrayElement(root *node, path []string) (*node, error) {
	parent, err := p.parentOf(root, path)
	if err != nil {
		return nil, err
	}
	last := path[len(path)-1]
	elem := newTable(originHeader)
	child, ok := parent.children[last]
	if !ok {
		parent.children[last] = &node{kind: kindArray, elems: []*node{elem}}
		return elem, nil
	}
	if child.kind != kindArray {
		return nil, p.errorf("array of tables %q conflicts with an earlier definition of the same name", last)
	}
	child.elems = append(child.elems, elem)
	return elem, nil
}
