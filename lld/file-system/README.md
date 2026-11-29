# In-Memory File System in Go

A lightweight, hierarchical file system implemented in Go. It stores directories, file contents and metadata entirely in memory, using an N-ary tree with hash-map-based child lookup. This project demonstrates low-level design, concurrency control, efficient data structures and the evolution toward a production-grade file system.

## Features

| Feature | Status |
| --- | --- |
| Recursive directory creation | Implemented |
| File creation and modification timestamps | Implemented |
| Read, overwrite and append binary content | Implemented |
| Sorted directory listing | Implemented |
| Recursive and non-recursive deletion | Implemented |
| Move and rename files/directories | Implemented |
| Absolute path normalization | Implemented |
| Thread safety using a global `sync.RWMutex` | Implemented |
| Fine-grained locking, block storage and quotas | Proposed |
| Inodes, links, snapshots and persistence | Proposed |

## Requirements and assumptions

- Single-process, volatile storage; all data is lost on restart.
- Paths are absolute and normalized using Go's `path.Clean`.
- Directory and file names are unique within their parent directory.
- `Mkdir` behaves like `mkdir -p`; `Touch` requires an existing parent.
- Writes require an existing file. Moves require an existing destination parent and do not overwrite existing entries.
- Permissions, symbolic links and full POSIX path semantics are outside the current implementation.

## Architecture

```mermaid
graph TD
    FS[FileSystem] --> Lock[Global RWMutex]
    FS --> Root[Root directory /]
    Root --> Home[home/]
    Root --> Var[var/]
    Home --> User[user/]
    Home --> Config[config.txt]
    User --> Notes[notes.txt]
    Var --> Log[log/]
```

Each directory stores its immediate children in a `map[string]*Node`. Files store their contents as byte slices. A path is resolved by walking the tree one component at a time.

### Core data structures

```go
type Node struct {
    name       string
    isDir      bool
    children   map[string]*Node
    content    []byte
    createdAt  time.Time
    modifiedAt time.Time
}

type FileSystem struct {
    root *Node
    mu   sync.RWMutex
}
```

```mermaid
classDiagram
    class FileSystem {
        -root *Node
        -mu sync.RWMutex
        +Mkdir(path) error
        +Touch(path) error
        +Write(path, content, appendMode) error
        +Append(path, content) error
        +Read(path) bytes, error
        +Ls(path) strings, error
        +Remove(path, recursive) error
        +Move(src, dst) error
    }
    class Node {
        -name string
        -isDir bool
        -children map
        -content bytes
        -createdAt time.Time
        -modifiedAt time.Time
    }
    FileSystem *-- Node : root
    Node *-- Node : children
```

### Why an N-ary tree instead of a flat path map?

A tree naturally represents directory hierarchy and supports listing immediate children, deleting subtrees and moving directories without rewriting every descendant path. A flat map offers fast exact-path lookup but requires additional indexing or prefix scans for hierarchical operations.

## API reference

| Method | Description |
| --- | --- |
| `NewFileSystem() *FileSystem` | Initialize an empty root directory |
| `Mkdir(p string) error` | Create missing directories recursively |
| `Touch(p string) error` | Create an empty file or update its modification time |
| `Write(p string, content []byte, appendMode bool) error` | Overwrite or append content |
| `Append(p string, content []byte) error` | Append to an existing file |
| `Read(p string) ([]byte, error)` | Return a defensive copy of file contents |
| `Ls(p string) ([]string, error)` | Return sorted child names, or the file name |
| `Remove(p string, recursive bool) error` | Delete a file or directory |
| `Move(src, dst string) error` | Move or rename a node |

## Usage

The following example assumes it is placed in a test file in the `filesystem` package. No external dependencies are required by the core implementation.

```go
func ExampleFileSystem() {
    fs := NewFileSystem()

    must := func(err error) {
        if err != nil {
            panic(err)
        }
    }

    must(fs.Mkdir("/home/user"))
    must(fs.Touch("/home/user/notes.txt"))
    must(fs.Write("/home/user/notes.txt", []byte("Hello"), false))
    must(fs.Append("/home/user/notes.txt", []byte(" World")))

    data, err := fs.Read("/home/user/notes.txt")
    must(err)
    fmt.Println(string(data))

    files, err := fs.Ls("/home/user")
    must(err)
    fmt.Println(files)

    must(fs.Move("/home/user/notes.txt", "/home/notes.txt"))
    must(fs.Remove("/home/user", false))

    // Output:
    // Hello World
    // [notes.txt]
}
```

Import `fmt` in the example test file. From the repository's Go module root, run:

```bash
go test ./...
go test -race ./...
go vet ./...
```

If the repository does not yet have a Go module, initialize one with `go mod init <module-path>` first.

## Implementation details

### Path resolution

```mermaid
flowchart LR
    A[Absolute path] --> B[Normalize path]
    B --> C[Split into components]
    C --> D[Start at root]
    D --> E[Lookup child in map]
    E --> F{More components?}
    F -->|Yes| E
    F -->|No| G[Return node]
```

`splitPath` validates absolute paths and normalizes them. `traverse` walks the tree, rejecting missing entries and attempts to traverse through a regular file. Callers must hold the appropriate filesystem lock.

### File operations

- **Create:** Resolve the parent and insert a new node into its child map.
- **Read:** Return a copy of the byte slice to prevent external mutation.
- **Write:** Copy the supplied content for overwrite; append to the existing slice for append mode.
- **List:** Collect child names and sort them for deterministic output.
- **Delete:** Detach the node from its parent; Go's garbage collector eventually reclaims unreachable data.
- **Move:** Validate both paths, reject cycles and destination collisions, then detach and reattach the same node under one write lock. File contents are not copied.

### Concurrency model

The global `sync.RWMutex` protects both namespace and file contents. Reads and listings acquire a read lock; mutations acquire a write lock. This makes operations atomic relative to other filesystem operations and prevents concurrent map access races. The trade-off is that unrelated writes are serialized and large reads can delay writers.

## Complexity analysis

Let `D` be path depth, `K` the number of immediate children, `B` the bytes read or written, and `F` the existing file size.

| Operation | Expected time |
| --- | --- |
| Path lookup | O(D) |
| Mkdir / Touch | O(D) |
| Read / overwrite | O(D + B) |
| Append | O(D + B) amortized; O(D + F + B) on reallocation |
| List | O(D + K log K) |
| Remove | O(D), excluding garbage collection |
| Move | O(Dsrc + Ddst) |

Path parsing and string hashing also depend on path length. Sorting costs assume bounded name lengths. Space is O(N + S) for N nodes and S allocated content bytes, excluding unbounded name lengths and runtime overhead.

## Design improvements

### 1. Fine-grained concurrency

Introduce a namespace RWMutex and per-file RWMutexes. Initially, hold the namespace read lock throughout file I/O and the file lock while accessing content. Namespace mutations take the namespace write lock. This permits independent file writes to run concurrently while preventing stale-path races.

```mermaid
graph TD
    NS[Namespace RWMutex] --> A[File A lock]
    NS --> B[File B lock]
    A --> DA[File A data]
    B --> DB[File B data]
```

For further scaling, use directory-level locks and lock coupling or validated traversal with lifecycle management. Multi-node operations need a consistent lock ordering using immutable node IDs, plus ancestry revalidation to prevent cycles and deadlocks.

### 2. Block-based storage

Replace a contiguous byte slice with fixed-size blocks (for example, 4 KiB).

```go
type FileData struct {
    blocks [][]byte
    size   int64
}
```

```mermaid
graph LR
    F[File metadata] --> A[Block 0]
    F --> B[Block 1]
    F --> C[Block 2]
```

This avoids copying entire files during growth and enables partial reads, random writes and copy-on-write. A map from block index to block data can support sparse files. The trade-off is additional metadata, fragmentation and block management.

### 3. Memory capacity and quotas

Track allocated bytes and reserve additional capacity atomically before writes. Reject writes that exceed the configured limit and release reservations on failure. Account for block capacity, metadata and shared references rather than only logical file size. A logical quota does not guarantee a strict Go process RSS limit because of allocator and garbage collector overhead.

### 4. Inode-based architecture and links

Separate directory entries (names) from inodes (identity, metadata and data).

```mermaid
graph TD
    A[original.txt] --> I[Inode 101]
    B[hardlink.txt] --> I
    I --> D[Data blocks]
    S[Symbolic link] -. target path .-> A
```

Hard links share an inode; symbolic links store a target path. Maintain link and open-handle counts, reclaiming data only when both reach zero. Disallow directory hard links in the simplified design and bound symbolic-link resolution to detect loops.

### 5. File descriptors and partial I/O

Introduce `Open`, `Close`, `ReadAt`, `WriteAt` and `Seek`. File handles reference inodes and maintain independent offsets. An open handle remains valid after its directory entry is removed. Define append atomicity and synchronization for shared handles.

### 6. Snapshots and rollback

Use persistent namespace metadata and reference-counted immutable blocks. A snapshot retains a root version; writes copy modified blocks and affected metadata paths. Snapshot creation can be O(1) with a persistent tree, while writes incur copy-on-write overhead. Reclaim blocks when no live version references them.

### 7. Optional persistence and recovery

Add a write-ahead log (WAL) and periodic checkpoints if crash recovery is required. Persist committed mutations before acknowledging durable writes, replay valid records on startup and truncate the WAL after a durable checkpoint. This changes the original purely in-memory design into a memory-first persistent system.

## Edge cases and testing strategy

| Scenario | Expected result |
| --- | --- |
| Relative path | Reject |
| Root deletion or move | Reject |
| Missing parent for Touch | Reject |
| File used as intermediate directory | Reject |
| Read or write a directory | Reject |
| File/directory name collision | Reject |
| Delete non-empty directory without recursive flag | Reject |
| Move directory into its descendant | Reject |
| Move to existing destination | Reject |
| Modify returned read buffer | Stored content remains unchanged |
| Concurrent append operations | No lost writes or data races |
| Concurrent move and read | Operations observe a consistent namespace |

Use table-driven tests for path validation and API behavior, concurrent goroutine tests with the race detector, and benchmarks for deep paths, wide directories, large files and mixed read/write workloads.

## Roadmap

- [ ] Add typed errors and stricter path validation (including NUL characters and explicit trailing-slash semantics).
- [ ] Add unit tests, race tests and benchmarks.
- [ ] Introduce per-file locking and benchmark contention.
- [ ] Implement block storage and partial I/O.
- [ ] Implement capacity accounting and per-user quotas.
- [ ] Separate directory entries and inodes; support file handles and links.
- [ ] Add copy-on-write snapshots and rollback.
- [ ] Explore optional WAL-based recovery.

## Key design trade-offs

| Decision | Benefit | Trade-off |
| --- | --- | --- |
| Tree + hash map | Efficient hierarchical operations | Lookup scales with path depth |
| Global RWMutex | Simple correctness | Write contention |
| Byte slices | Simple binary storage | Large reallocations and copies |
| Defensive copies | Safe ownership | Additional allocation and copying |
| In-memory storage | Low-latency access | Volatility and RAM limits |

## References

- [Go sync package](https://pkg.go.dev/sync)
- [Go path package](https://pkg.go.dev/path)
- [Go race detector](https://go.dev/doc/articles/race_detector)
- [LeetCode 588: Design In-Memory File System](https://leetcode.com/problems/design-in-memory-file-system/)

---

This project is intended as a low-level design and systems engineering exercise. Advanced features are proposed extensions, not claims of completed implementation.
