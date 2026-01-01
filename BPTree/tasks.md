# Tasks for this section

1. Design a node format that contains all the necessary bits.
2. Manipulate nodes in a copy-on-write fashion (insert and delete keys).
3. Split and merge nodes.
4. Tree insertion and deletion.


## 1. Node Format

All B+tree nodes are the same size for later use of the free list. 
The main use of this is to decide a node size and split the nodes when required based on the size.


### Components of the Node Format 

1. A fixed-size header, which contains:
   -  The type of node (leaf or internal).
   -  The number of keys.
2. A list of pointers to child nodes for internal nodes.
3. A list of KV pairs.
4. A list of offsets to KVs, which can be used to binary search KVs.

```plaintext
| type | nkeys | pointers | offsets | key-values | unused |
| 2B | 2B | nkeys * 8B | nkeys * 2B | ... | |

format of kv pair:
| klen | vlen | key | val |
| 2B | 2B | ... | ... |

```



