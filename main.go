package main

import (
	"simpleDB/BPTree"
)

func main() {
	myTree := Bptree.NewC()
	myTree.Add("0", "Hello")
	myTree.PrintTree()
}
