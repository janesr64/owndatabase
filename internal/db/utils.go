package db

import "io"

// MultiClosers aggregates Close calls so the KV store can tear down all
// owned resources (WAL file, metadata file, SSTable files) with one call.
// The first error is returned; remaining Close calls still execute.
type MultiClosers []io.Closer

func (mc *MultiClosers) Close() (reterr error) {
	for _, item := range *mc {
		if err := item.Close(); err != nil {
			reterr = err
		}
	}
	*mc = nil
	return reterr
}
