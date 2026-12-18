# mini-library for consistency hashing

## Main interface

```go
r := consistenthashing.NewRing([]string{"server-1", "server-2"})

r.AddNode("server-3")
node := r.GetRelevantNode("video-123")
r.RemoveNode("server-1")
```
