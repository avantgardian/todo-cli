# Todo CLI

A simple, robust command-line task manager built in Go.

This project was built as a learning exercise to master Go fundamentals: Structs, Slices, File I/O, JSON serialization, and Interactive Shells.

## Features

*   **Task Management**: Add, List, Complete, and Delete tasks.
*   **Persistence**: Automatically saves your tasks to `tasks.json`.
*   **Interactive Mode**: A shell-like interface for rapid task management.
*   **Cross-Platform**: Compiles to a single binary for macOS, Linux, or Windows.

## Installation

You can build the binary yourself if you have Go installed:

```bash
git clone https://github.com/avantgardian/todo-cli.git
cd todo-cli
go build -o todo-app
```

## Usage

### Interactive Mode (Recommended)
Run the app without arguments to enter the interactive shell:

```bash
./todo-app
```

**Session Example:**
```text
> add Learn Go
Task added: Learn Go (ID: 1)
> list
ID   Task       Status
1    Learn Go   Pending
> complete 1
Task 1 marked as complete.
> exit
```

### CLI Mode
You can also run single commands directly from your terminal:

```bash
./todo-app add "Buy Milk"
./todo-app list
./todo-app delete 1
```
