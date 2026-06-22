# ASCII-Art Output

## Description

ASCII-Art Output is a Go program that converts text into ASCII-Art using different banner styles and allows the result to be written to a text file using the `--output=` flag.

Originally developed as a team project during the Zone01 curriculum.
Repository later cleaned and maintained as part of my personal portfolio.

Supported banners:

* thinkertoy
* shadow
* standard

## Usage

Terminal output:

```bash
go run . "Hello"
go run . "Hello" standard
go run . "Hello" shadow
```

File output:

```bash
go run . --output=banner.txt "Hello" standard
```

Display the generated file:

```bash
cat banner.txt
```

## Example

```bash
go run . --output=result.txt "Hello There!" shadow
```

## Learning Objectives

This project helped practice:

* File creation and writing with `os.WriteFile`
* Command-line argument parsing
* String manipulation
* Error handling
* Reusing and extending an existing codebase
* Working with multiple banner templates

## Authors

broken-eyes-dev
