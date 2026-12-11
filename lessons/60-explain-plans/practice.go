package main

import "errors"

var errIndexName = errors.New("index name is empty or whitespace")

func countIndexScans(root planNode, name string) (int, error) {
	return 0, errors.New("TODO: count nodes that scan the named index")
}
