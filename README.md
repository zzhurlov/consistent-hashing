# mini-library for consistency hashing

## Main interface

'replicas' - amount of virtual nodes for each physical node (0 <= replicas <= 4096)
if 'replicas' == 0 => default = 256 for each physical node

```go
r := consistenthashing.NewRing([]string{"server-1", "server-2"}, 0)

r.AddNode("server-3")
node := r.GetNode("video-123")
r.RemoveNode("server-1")
```
