package Bptree

import (
	"encoding/binary"
	"fmt"
	"unsafe"
)

const HEADER = 4
// setting the page size to this value means that we have to restrict the key and val size as well to be under 4K.
const BTREE_PAGE_SIZE = 4096
const BTREE_MAX_KEY_SIZE = 1000
const BTREE_MAX_VAL_SIZE = 3000

func init() {
	// 8: Child ptr, 2: key length, 4: value length
	node1max := HEADER + 8 + 2 + 4 + BTREE_MAX_KEY_SIZE + BTREE_MAX_VAL_SIZE
	Assert(node1max <= BTREE_PAGE_SIZE) // maximum KV
}

type BNode struct{ 
	data []byte // can be dumped to the disk 
}


type BTree struct{
	root uint64

	/*
	These are some callbacks which will helps us create an abstraction between OS and the program
	get reads a page from disk.
	new allocates and writes a new page (copy-on-write).
	del deallocates a page.
	*/
	get func(uint64) []byte // deref a ptr
	new func([]byte) uint64 // allocate a new page 
	del func(uint64)
}

/*
## Node Format
| type | nkeys | pointers | offsets | key-values | unused |
| 2B | 2B | nkeys * 8B | nkeys * 2B | ... | |

## KV Format
| klen | vlen | key | val |
| 2B | 2B | ... | ... |
*/

const (
	BNODE_NODE = 1		// only keys (no values)
	BNODE_LEAF = 2		// keys and values
)


func (node BNode) btype() uint16 {
	/*
		Take bytes 0 and 1, interpret them as a little-endian 16-bit number
		1 -> internal node
		2 -> leaf node 
	*/
	return binary.LittleEndian.Uint16(node.data[0:2])
}

func (node BNode) nkeys() uint16 {
	/*
		Take bytes 2 and 3 interpret them as a little-endian 16-bit number 
		basically tells you how many keys does the node contain.
	*/
	return binary.LittleEndian.Uint16(node.data[2:4])
}

func (node BNode) setHeader(btype uint16, nkeys uint16) {
	binary.LittleEndian.PutUint16(node.data[0:2], btype)
	binary.LittleEndian.PutUint16(node.data[2:4], nkeys)
}


// pointers
/*
	Byte offset →
0       4       12      20      28
|-------|-------|-------|-------|
|Header | Ptr 0 | Ptr 1 | Ptr 2 |
| 4 B   | 8 B   | 8 B   | 8 B   |

*/
func (node BNode) getPtr(idx uint16) uint64 {
	Assert(idx < node.nkeys())
	pos := HEADER + 8*idx
	return binary.LittleEndian.Uint64(node.data[pos:])
}

func (node BNode) setPtr(idx uint16, val uint64) {
    Assert(idx < node.nkeys())
    pos := HEADER + 8*idx
    binary.LittleEndian.PutUint64(node.data[pos:], val)
}

// offset list
func offsetPos(node BNode, idx uint16) uint16 {
	Assert(1 <= idx && idx <= node.nkeys())
	return HEADER + 8*node.nkeys() + 2*(idx-1)
}

func (node BNode) getOffset(idx uint16) uint16 {
	if idx == 0 {
		return 0
	}
	return binary.LittleEndian.Uint16(node.data[offsetPos(node, idx):])
}

func (node BNode) setOffset(idx uint16, offset uint16){
	Assert(1 <= idx && idx <= node.nkeys())
	pos := offsetPos(node, idx)
	binary.LittleEndian.PutUint16(node.data[pos:], offset)
}

// key-values
func (node BNode) kvPos(idx uint16) uint16 {
	Assert(idx <= node.nkeys())
	return HEADER + 8*node.nkeys() + 2*node.nkeys() + node.getOffset(idx)
}


func (node BNode) getKey(idx uint16) []byte {
	Assert(idx < node.nkeys())
	pos := node.kvPos(idx)
	klen := binary.LittleEndian.Uint16(node.data[pos:])
	return node.data[pos+HEADER:][:klen]
}

func (node BNode) getVal(idx uint16) []byte {
    Assert(idx < node.nkeys())
    pos := node.kvPos(idx)
    klen := binary.LittleEndian.Uint16(node.data[pos+0:])
    vlen := binary.LittleEndian.Uint16(node.data[pos+2:])
    return node.data[pos+HEADER+klen:][:vlen]
}

// node size in bytes
func (node BNode) nbytes() uint16 {
	return node.kvPos(node.nkeys())
}


// tree container struct
type C struct {
	tree  BTree
	ref   map[string]string // reference map to record each b-tree update
	pages map[uint64]BNode  // hashmap to hold pages in-memory, no disk persistence yet
}

func NewC() *C {
	pages := map[uint64]BNode{}

	return &C{
		tree: BTree{
			get: func(ptr uint64) []byte {
				node, ok := pages[ptr]
				Assert(ok, "Node not found in pages!")
				return node.data
			},
			new: func(data []byte) uint64 {
				Assert(len(data) <= BTREE_PAGE_SIZE, "Node too large!")
				key := uint64(uintptr(unsafe.Pointer(&data[0])))
				pages[key] = BNode{data: data}
				return key
			},
			del: func(ptr uint64) {
				_, ok := pages[ptr]
				Assert(ok, "Node not found in pages!")
				delete(pages, ptr)
			},
		},
		ref:   map[string]string{},
		pages: pages,
	}
}

func (c *C) Add(key string, val string) {
	c.tree.Insert([]byte(key), []byte(val))
	c.ref[key] = val
}

func (c *C) Del(key string) bool {
	delete(c.ref, key)
	return c.tree.Delete([]byte(key))
}

func (c *C) PrintTree() {
	// fmt.Printf("Root page: %d\n", c.pages[c.tree.root])
	fmt.Println("Pages:")
	for pt, node := range c.pages {
		fmt.Println("Pointer:", pt)
		fmt.Println("BNode data:", node.data)
	}
}





