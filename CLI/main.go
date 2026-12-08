package main

import (
	"crypto/sha256"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

//go:embed highlighters/yasl.tmLanguage.json
var highlighterFS embed.FS

func printHelp() {
	fmt.Println(`YASL CLI (Yet Another Settings Language)

Usage:
  yasl <command> [arguments]

Commands:
  init                        Create a new config.ya template
  tojson <file>               Convert YASL to JSON
  fromjson <file>             Convert JSON to YASL
  fmt <file>                  Format and align a YASL file
  minify <file>               Strip comments and whitespace
  check <file>                Validate YASL syntax
  env <file>                  Print with expanded env variables
  get <file> <key>            Get a specific value by key
  set <file> <k> <v>          Set a value in-place
  del <file> <key>            Delete a key from the file
  keys <file>                 List all top-level keys
  has <file> <key>            Check if a key exists
  merge <f1> <f2>             Deep merge two YASL files
  hash <file>                 Print SHA-256 hash
  ast <file>                  Print the raw AST
  watch <file>                Auto-format file on save
  type <file> <key>           Check the data type of a key
  diff <f1> <f2>              Compare two YASL files
  flatten <file>              Flatten nested keys
  highlight <vscode|nvim>     Install syntax highlighting
  tui                         Launch the interactive terminal UI
  --help, -h                  Show this help menu`)
}

func checkArgs(args []string, required int, usage string) {
	if len(args) < required {
		fmt.Printf("Error: Missing arguments.\nUsage: yasl %s\n", usage)
		os.Exit(1)
	}
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		printHelp()
		return
	}

	command := args[0]

	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("Error: Internal parser crash. Details: %v\n", r)
			os.Exit(1)
		}
	}()

	switch command {
	case "init":
		cmdInit()
	case "tojson":
		checkArgs(args, 2, "tojson <file>")
		cmdToJSON(args[1])
	case "fromjson":
		checkArgs(args, 2, "fromjson <file>")
		cmdFromJSON(args[1])
	case "fmt":
		checkArgs(args, 2, "fmt <file>")
		cmdFormat(args[1], false)
	case "minify":
		checkArgs(args, 2, "minify <file>")
		cmdFormat(args[1], true)
	case "check":
		checkArgs(args, 2, "check <file>")
		cmdCheck(args[1])
	case "env":
		checkArgs(args, 2, "env <file>")
		cmdEnv(args[1])
	case "get":
		checkArgs(args, 3, "get <file> <key>")
		cmdGet(args[1], args[2])
	case "set":
		checkArgs(args, 4, "set <file> <key> <value>")
		cmdSet(args[1], args[2], args[3])
	case "del":
		checkArgs(args, 3, "del <file> <key>")
		cmdDel(args[1], args[2])
	case "keys":
		checkArgs(args, 2, "keys <file>")
		cmdKeys(args[1])
	case "has":
		checkArgs(args, 3, "has <file> <key>")
		cmdHas(args[1], args[2])
	case "merge":
		checkArgs(args, 3, "merge <file1> <file2>")
		cmdMerge(args[1], args[2])
	case "hash":
		checkArgs(args, 2, "hash <file>")
		cmdHash(args[1])
	case "ast":
		checkArgs(args, 2, "ast <file>")
		cmdAST(args[1])
	case "watch":
		checkArgs(args, 2, "watch <file>")
		cmdWatch(args[1])
	case "type":
		checkArgs(args, 3, "type <file> <key>")
		cmdType(args[1], args[2])
	case "diff":
		checkArgs(args, 3, "diff <file1> <file2>")
		cmdDiff(args[1], args[2])
	case "flatten":
		checkArgs(args, 2, "flatten <file>")
		cmdFlatten(args[1])
	case "highlight":
		checkArgs(args, 2, "highlight <vscode|nvim>")
		cmdHighlight(args[1])
	case "tui":
		StartTUI()
	default:
		fmt.Printf("Error: Unknown command '%s'.\nRun 'yasl --help' for usage.\n", command)
	}
}

func cmdInit() {
	content := `>> Welcome to YASL! <<
name    : my_project
version : 1.0.0

server {
  host : localhost
  port : 8080
}
`
	err := os.WriteFile("config.ya", []byte(content), 0644)
	if err != nil {
		fmt.Println("Error: Could not create config.ya.")
		return
	}
	fmt.Println("Created config.ya")
}

func cmdToJSON(file string) {
	src := readFile(file)
	doc := NewParser(src).ParseDocument()
	dict := toMap(doc.Entries)
	jsonBytes, _ := json.MarshalIndent(dict, "", "  ")
	outFile := strings.TrimSuffix(file, ".ya") + ".json"
	err := os.WriteFile(outFile, jsonBytes, 0644)
	if err != nil {
		fmt.Printf("Error: Could not save to %s\n", outFile)
		return
	}
	fmt.Println("Converted to", outFile)
}

func cmdFromJSON(file string) {
	data := readFile(file)
	var parsed map[string]interface{}
	err := json.Unmarshal([]byte(data), &parsed)
	if err != nil {
		fmt.Println("Error: Invalid JSON file.")
		return
	}

	var sb strings.Builder
	for k, v := range parsed {
		sb.WriteString(fmt.Sprintf("%s : %v\n", k, v))
	}
	outFile := strings.TrimSuffix(file, ".json") + ".ya"
	os.WriteFile(outFile, []byte(sb.String()), 0644)
	fmt.Println("Converted to", outFile)
}

func cmdFormat(file string, minify bool) {
	src := readFile(file)
	doc := NewParser(src).ParseDocument()
	var out strings.Builder
	if !minify && doc.Comment != "" {
		out.WriteString(">> " + doc.Comment + " <<\n")
	}

	maxKeyLen := 0
	for _, e := range doc.Entries {
		if len(e.Key) > maxKeyLen {
			maxKeyLen = len(e.Key)
		}
	}

	for _, e := range doc.Entries {
		if minify {
			out.WriteString(fmt.Sprintf("%s:%v ", e.Key, stringifyNode(e.Value)))
		} else {
			padding := strings.Repeat(" ", maxKeyLen-len(e.Key))
			out.WriteString(fmt.Sprintf("%s%s : %s", e.Key, padding, stringifyNode(e.Value)))
			if e.Comment != "" {
				out.WriteString("  >> " + e.Comment + " <<")
			}
			out.WriteString("\n")
		}
	}
	os.WriteFile(file, []byte(out.String()), 0644)
	fmt.Println("Formatted", file)
}

func cmdCheck(file string) {
	src := readFile(file)
	NewParser(src).ParseDocument()
	fmt.Printf("%s is valid YASL\n", file)
}

func cmdEnv(file string) {
	src := readFile(file)
	doc := NewParser(src).ParseDocument()
	dict := toMap(doc.Entries)
	jsonBytes, _ := json.MarshalIndent(dict, "", "  ")
	fmt.Println(string(jsonBytes))
}

func cmdGet(file, key string) {
	src := readFile(file)
	doc := NewParser(src).ParseDocument()
	for _, e := range doc.Entries {
		if e.Key == key {
			fmt.Println(stringifyNode(e.Value))
			return
		}
	}
	fmt.Printf("Error: Key '%s' not found in %s\n", key, file)
}

func cmdSet(file, key, value string) {
	src := readFile(file)
	re := regexp.MustCompile(`(?m)^\s*` + key + `\s*:.*$`)
	if !re.MatchString(src) {
		fmt.Printf("Error: Key '%s' not found in %s. Cannot update.\n", key, file)
		return
	}
	newSrc := re.ReplaceAllString(src, key+" : "+value)
	os.WriteFile(file, []byte(newSrc), 0644)
	fmt.Printf("Updated %s to %s\n", key, value)
}

func cmdDel(file, key string) {
	src := readFile(file)
	re := regexp.MustCompile(`(?m)^\s*` + key + `\s*:.*\n?`)
	if !re.MatchString(src) {
		fmt.Printf("Error: Key '%s' not found in %s. Cannot delete.\n", key, file)
		return
	}
	newSrc := re.ReplaceAllString(src, "")
	os.WriteFile(file, []byte(newSrc), 0644)
	fmt.Printf("Deleted %s from %s\n", key, file)
}

func cmdKeys(file string) {
	src := readFile(file)
	doc := NewParser(src).ParseDocument()
	fmt.Println("Top-level keys:")
	for _, e := range doc.Entries {
		fmt.Printf("- %s\n", e.Key)
	}
}

func cmdHas(file, key string) {
	src := readFile(file)
	doc := NewParser(src).ParseDocument()
	for _, e := range doc.Entries {
		if e.Key == key {
			fmt.Println("true")
			return
		}
	}
	fmt.Println("false")
}

func cmdMerge(file1, file2 string) {
	map1 := toMap(NewParser(readFile(file1)).ParseDocument().Entries)
	map2 := toMap(NewParser(readFile(file2)).ParseDocument().Entries)
	for k, v := range map2 {
		map1[k] = v
	}
	jsonBytes, _ := json.MarshalIndent(map1, "", "  ")
	outFile := "merged.ya"
	os.WriteFile(outFile, []byte(string(jsonBytes)), 0644)
	fmt.Println("Merged files into", outFile)
}

func cmdHash(file string) {
	data := readFile(file)
	hash := sha256.Sum256([]byte(data))
	fmt.Printf("%x\n", hash)
}

func cmdAST(file string) {
	src := readFile(file)
	doc := NewParser(src).ParseDocument()
	fmt.Printf("%#v\n", doc)
}

func cmdWatch(file string) {
	fmt.Printf("Watching %s for changes... (Press Ctrl+C to stop)\n", file)
	lastMod := time.Now()
	for {
		time.Sleep(1 * time.Second)
		info, err := os.Stat(file)
		if err != nil {
			continue
		}
		if info.ModTime().After(lastMod) {
			lastMod = info.ModTime()
			cmdFormat(file, false)
			fmt.Printf("[%s] Auto-formatted %s\n", time.Now().Format("15:04:05"), file)
		}
	}
}

func cmdType(file, key string) {
	src := readFile(file)
	doc := NewParser(src).ParseDocument()
	for _, e := range doc.Entries {
		if e.Key == key {
			switch e.Value.(type) {
			case *StringNode:
				fmt.Println("string")
			case *IntNode:
				fmt.Println("integer")
			case *FloatNode:
				fmt.Println("float")
			case *BoolNode:
				fmt.Println("boolean")
			case *ObjectNode:
				fmt.Println("block")
			case *ArrayNode:
				fmt.Println("array")
			case *NullNode:
				fmt.Println("null")
			default:
				fmt.Println("unknown")
			}
			return
		}
	}
	fmt.Printf("Error: Key '%s' not found.\n", key)
}

func cmdDiff(file1, file2 string) {
	map1 := toMap(NewParser(readFile(file1)).ParseDocument().Entries)
	map2 := toMap(NewParser(readFile(file2)).ParseDocument().Entries)
	for k, v1 := range map1 {
		v2, exists := map2[k]
		if !exists {
			fmt.Printf("- %s: %v\n", k, v1)
		} else if fmt.Sprintf("%v", v1) != fmt.Sprintf("%v", v2) {
			fmt.Printf("~ %s: %v -> %v\n", k, v1, v2)
		}
	}
	for k, v2 := range map2 {
		if _, exists := map1[k]; !exists {
			fmt.Printf("+ %s: %v\n", k, v2)
		}
	}
}

func cmdFlatten(file string) {
	doc := NewParser(readFile(file)).ParseDocument()
	flat := flattenEntries(doc.Entries, "")
	var keys []string
	for k := range flat {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Printf("%s : %s\n", k, flat[k])
	}
}

func cmdHighlight(ide string) {
	data, err := fs.ReadFile(highlighterFS, "highlighters/yasl.tmLanguage.json")
	if err != nil {
		fmt.Println("Error: Could not read embedded grammar file.")
		return
	}

	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Println("Error: Could not find home directory.")
		return
	}

	switch ide {
	case "vscode":
		destDir := filepath.Join(home, ".vscode", "extensions", "yasl-syntax")
		os.MkdirAll(destDir, 0755)
		pkg := `{
	"name": "yasl-syntax",
	"displayName": "YASL Syntax",
	"description": "Syntax highlighting for YASL",
	"version": "0.1.0",
	"engines": { "vscode": "^1.0.0" },
	"contributes": {
		"languages": [{
			"id": "yasl",
			"aliases": ["YASL", "yasl"],
			"extensions": [".ya"]
		}],
		"grammars": [{
			"language": "yasl",
			"scopeName": "source.yasl",
			"path": "./yasl.tmLanguage.json"
		}]
	}
}`
		os.WriteFile(filepath.Join(destDir, "package.json"), []byte(pkg), 0644)
		os.WriteFile(filepath.Join(destDir, "yasl.tmLanguage.json"), data, 0644)
		fmt.Println("Installed YASL syntax highlighting for VS Code. Please restart VS Code.")

	case "pycharm", "jetbrains":
		destDir := filepath.Join(home, ".config", "JetBrains", "YASL")
		os.MkdirAll(destDir, 0755)
		os.WriteFile(filepath.Join(destDir, "yasl.tmLanguage.json"), data, 0644)
		fmt.Println("Installed YASL for JetBrains. Note: PyCharm requires importing TextMate bundles via settings.")

	case "neovim", "nvim":
		destDir := filepath.Join(home, ".config", "nvim", "syntax")
		os.MkdirAll(destDir, 0755)
		os.WriteFile(filepath.Join(destDir, "yasl.vim"), []byte(`syntax keyword yaslBool true false null
syntax match yaslComment ">>.*<<"
syntax match yaslKey "^\s*\zs[a-zA-Z0-9_.-]\+\ze\s*:"
highlight link yaslComment Comment
highlight link yaslKey Identifier
highlight link yaslBool Boolean`), 0644)
		fmt.Println("Installed Neovim syntax highlighting.")

	default:
		fmt.Println("Error: Unknown IDE. Use 'vscode', 'pycharm', or 'neovim'.")
	}
}

func readFile(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Printf("Error: File '%s' not found. Please check the path.\n", path)
		os.Exit(1)
	}
	return string(data)
}

func toMap(entries []Entry) map[string]interface{} {
	result := make(map[string]interface{})
	for _, e := range entries {
		switch v := e.Value.(type) {
		case *StringNode:
			re := regexp.MustCompile(`\$([A-Za-z0-9_]+)`)
			val := re.ReplaceAllStringFunc(v.Value, func(m string) string {
				return os.Getenv(m[1:])
			})
			result[e.Key] = val
		case *IntNode:
			result[e.Key] = v.Value
		case *FloatNode:
			result[e.Key] = v.Value
		case *BoolNode:
			result[e.Key] = v.Value
		case *ObjectNode:
			result[e.Key] = toMap(v.Entries)
		}
	}
	return result
}

func stringifyNode(n Node) string {
	switch v := n.(type) {
	case *StringNode:
		if v.Style == "bare" {
			return v.Value
		}
		return fmt.Sprintf("\"%s\"", v.Value)
	case *IntNode:
		return fmt.Sprintf("%d", v.Value)
	case *FloatNode:
		return fmt.Sprintf("%f", v.Value)
	case *BoolNode:
		return fmt.Sprintf("%t", v.Value)
	case *NullNode:
		return "null"
	case *ObjectNode:
		return "{...}"
	case *RefNode:
		return "*" + v.Name
	}
	return "null"
}