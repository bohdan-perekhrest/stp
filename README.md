# STP - Simple Text Presenter

Inspired by `sent` from suckless community.
Written in Go lang, avaialable in mac and linux.

Uses plain text files to describe the slides and can also display images. Every paragraph represents a slide in the
presentation. The presention displayed in window colored black on white.  The content of each slide is automatically
scaled to fit the window.

## Usage

```sh
stp [FILE]
```

If FILE is omitted or equals -, stdin will be read. Produce image slides by prepending a @ in front of the filename as a
single paragraph. Lines starting with # will be ignored. A \\` at the beginning of the line escapes @ and #`.
