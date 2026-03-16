//go:build fuse_write

package fuse

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"syscall"
)

var _ = (fs.NodeWriter)((*EndpointInode)(nil))
var _ = (fs.NodeSetattrer)((*EndpointInode)(nil))

func (f *EndpointInode) Write(ctx context.Context, fh fs.FileHandle, data []byte, off int64) (written uint32, errno syscall.Errno) {
	r := bytes.NewReader(data)
	s := bufio.NewScanner(r)
	for s.Scan() {
		fmt.Printf("%q\n", s.Text())
	}
	return uint32(len(data)), fs.OK
}

func (f *EndpointInode) Setattr(ctx context.Context, fh fs.FileHandle, in *fuse.SetAttrIn, out *fuse.AttrOut) syscall.Errno {
	f.mu.Lock()
	defer f.mu.Unlock()
	//out.Attr = f.Attr
	return fs.OK
}
