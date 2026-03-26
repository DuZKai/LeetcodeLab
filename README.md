# LeetCode Lab

This folder is an isolated mini Go module for LeetCode-like coding tasks.

## Goals

- Provide small algorithm problems for agent patch/fix validation.
- Keep tests deterministic and fast.
- Allow upload as a standalone GitHub repository later.

## Structure

- `cmd/run`: tiny runner for manual checks.
- `problems/twosum`: Two Sum.
- `problems/validparentheses`: Valid Parentheses.
- `problems/binarysearch`: Binary Search.
- `tasks.md`: suggested task templates for your agent pipeline.

## Quick Start

```bash
cd leetcode_lab
go test ./...
go run ./cmd/run
```

## For Agent Validation

Use one package at a time to keep signals clean, for example:

```bash
go test ./problems/twosum -count=1
```

Then create task prompts in your CodeTraceLab service using this repo URL and the same acceptance command.

