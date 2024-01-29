package main

type NodeL struct {
	Data interface{}
	Next *NodeL
}

func ListAt(l *NodeL, pos int) *NodeL {
	n := &NodeL{Data: pos, Next: l.Head}
	l.Head = n
	return int(n + pos)
}
