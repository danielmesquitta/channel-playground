# Channel Playground

A comprehensive test suite demonstrating Go channel behavior through practical examples. This project explores the nuances of buffered, unbuffered, nil, and closed channels to help understand Go concurrency patterns.

## What's Covered

### Unbuffered Channels

- Reading from unbuffered channels (blocks until a value is sent)
- Writing to unbuffered channels (blocks until a value is received)
- Safe read/write patterns using goroutines

### Buffered Channels

- Reading from non-empty buffered channels (non-blocking)
- Reading from empty buffered channels (blocks)
- Writing to non-full buffered channels (non-blocking)
- Writing to full buffered channels (blocks)

### Nil Channels

- Reading from nil channels (blocks)
- Writing to nil channels (blocks)

### Closed Channels

- Reading from closed channels (returns zero value and `ok = false`)
- Writing to closed channels (panics)
- Closing nil channels (panics)
- Closing already closed channels (panics)
- Closing buffered channels with remaining values (allows reading remaining values)

## Getting Started

### Prerequisites

- Go 1.25.2 or higher

### Installation

```bash
git clone https://github.com/danielmesquitta/channel-playground.git
cd channel-playground
go mod download
```

### Running the Tests

Run all tests:

```bash
go test
```

Run a specific test:

```bash
go test -run TestReadUnbufferedChannel
```
