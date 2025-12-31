# Tasks for this section

1. Design a node format that contains all the necessary bits.
2. Manipulate nodes in a copy-on-write fashion (insert and delete keys).
3. Split and merge nodes.
4. Tree insertion and deletion.


## 1. Node Format

All B+tree nodes are the same size for later use of the free list. 
The main use of this is to decide a node size and split the nodes when required based on the size.
