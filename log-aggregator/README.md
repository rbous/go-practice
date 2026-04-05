# Log Aggregator

A very small Go project for learning concurrency and TCP/IP.

## Goal

Build a simple TCP server that receives log lines from one or more clients and prints them to stdout.

This project is intentionally small so you can finish a working version in a couple of hours and still learn the important parts:

- how Go goroutines handle multiple connections
- how TCP behaves as a byte stream
- how to read newline-delimited messages
- how to shut down a server cleanly

## Scope

### Version 1

- start a TCP server
- accept multiple client connections
- read log lines from each connection
- print each line with a timestamp or client address
- handle client disconnects without crashing

### Optional Version 2

If you have time, add one extra feature:

- keep a count of messages per client
- store the last N log lines in memory
- add a simple shutdown signal

## What this project teaches

### Go concurrency

- launching goroutines per connection
- coordinating shared state safely
- avoiding goroutine leaks
- using channels or mutexes when needed

### TCP/IP

- TCP is a stream, not message-based
- a single `Read` may contain part of a line, one line, or many lines
- clients can disconnect at any time
- the server must handle partial data correctly

## Suggested shape of the program

- one listener goroutine accepts incoming connections
- one goroutine handles each client connection
- each handler reads data until `\n`
- complete lines are sent to a central logger or printed directly

## Non-goals

To keep the project small, skip these for now:

- authentication
- persistence
- databases
- retries
- batching
- compression
- custom binary protocols

## Success criteria

You know the project is working when:

- multiple clients can connect at the same time
- each sent line appears on the server
- disconnects do not break the server
- the server can stop without leaving stuck goroutines

## A good learning order

1. Get a single client to connect and send one line.
2. Make the server handle multiple lines from the same client.
3. Add a second client.
4. Make the server handle disconnects cleanly.
5. Add graceful shutdown if time remains.

## Notes

The current workspace is only a starting point. The code can grow from here once the server and client behavior are defined.
