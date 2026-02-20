package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"regexp"
	"strings"
)

type FileNode struct {
	Name     string
	IsDir    bool
	Children []*FileNode
}

func main() {
	startLine := flag.Int("start", 0, "Line number to start reading from (0 = start from beginning)")
	outFlag := flag.String("out", "", "Output the tree to stdout and exit (any non-empty value enables this)")
	flag.Parse()
	
	// Read and parse input
	scanner := bufio.NewScanner(os.Stdin)
	
	var rootDir string
	var currentDir string
	dirMap := make(map[string]*FileNode)
	
	// Match GitHub Actions timestamp prefix (e.g., "2026-02-20T10:47:45.8800202Z ")
	timestampPattern := regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d+Z\s+`)
	dirPattern := regexp.MustCompile(`^\s*Directory:\s+(.+)$`)
	itemPattern := regexp.MustCompile(`^([da-z-]+)\s+`)
	
	lineNum := 0
	foundDirectory := false
	consecutiveNonMatchLines := 0
	const maxConsecutiveNonMatch = 10 // Stop if we see 10 consecutive non-directory/file lines
	
	for scanner.Scan() {
		lineNum++
		
		// Skip lines before start line
		if lineNum < *startLine {
			continue
		}
		
		line := scanner.Text()
		
		// Strip GitHub Actions timestamp if present
		line = timestampPattern.ReplaceAllString(line, "")
		
		// Check if this is a directory header
		if match := dirPattern.FindStringSubmatch(line); match != nil {
			currentDir = match[1]
			if rootDir == "" {
				rootDir = currentDir
			}
			if dirMap[currentDir] == nil {
				dirMap[currentDir] = &FileNode{Name: currentDir, IsDir: true, Children: []*FileNode{}}
			}
			foundDirectory = true
			consecutiveNonMatchLines = 0
			continue
		}
		
		// Skip empty lines and header lines
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(line, "Mode ") || strings.HasPrefix(trimmed, "----") {
			continue
		}
		
		// Parse file/directory entries
		if match := itemPattern.FindStringSubmatch(line); match != nil {
			mode := match[1]
			
			// Extract the name (last column)
			parts := strings.Fields(line)
			if len(parts) < 4 {
				continue
			}
			name := parts[len(parts)-1]
			
			isDir := strings.HasPrefix(mode, "d")
			node := &FileNode{Name: name, IsDir: isDir, Children: []*FileNode{}}
			
			// Add to current directory's children
			if parent, exists := dirMap[currentDir]; exists {
				parent.Children = append(parent.Children, node)
			}
			
			// If it's a directory, add it to the map for future reference
			if isDir {
				fullPath := currentDir + "\\" + name
				dirMap[fullPath] = node
			}
			foundDirectory = true
			consecutiveNonMatchLines = 0
			continue
		}
		
		// If we've found directories and now seeing non-matching lines, count them
		if foundDirectory && trimmed != "" {
			consecutiveNonMatchLines++
			if consecutiveNonMatchLines >= maxConsecutiveNonMatch {
				// We've moved past the directory listing section
				break
			}
		}
	}
	
	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
		os.Exit(1)
	}
	
	// Check if we should just output and exit
	if *outFlag != "" {
		// Print the tree starting from root
		if root, exists := dirMap[rootDir]; exists {
			fmt.Println(rootDir)
			printTree(root.Children, "", true)
		} else if rootDir == "" {
			fmt.Fprintf(os.Stderr, "No directory structure found\n")
			if *startLine > 0 {
				fmt.Fprintf(os.Stderr, "Note: Started reading from line %d, but no file listings found\n", *startLine)
			}
			os.Exit(1)
		}
		return
	}
	
	// Build file map for interactive mode
	fileMap := buildFileMap(dirMap, rootDir)
	
	// Enter interactive mode
	interactiveMode(fileMap)
}

func printTree(nodes []*FileNode, prefix string, isRoot bool) {
	for i, node := range nodes {
		isLast := i == len(nodes)-1
		
		// Determine the characters to use
		var branch, continuation string
		if isLast {
			branch = "└── "
			continuation = "    "
		} else {
			branch = "├── "
			continuation = "│   "
		}
		
		// Print the current node
		fmt.Printf("%s%s%s\n", prefix, branch, node.Name)
		
		// Print children if it's a directory
		if node.IsDir && len(node.Children) > 0 {
			printTree(node.Children, prefix+continuation, false)
		}
	}
}

func buildFileMap(dirMap map[string]*FileNode, rootDir string) map[string][]string {
	fileMap := make(map[string][]string)
	
	var traverse func(currentPath string, node *FileNode)
	traverse = func(currentPath string, node *FileNode) {
		for _, child := range node.Children {
			childPath := currentPath + "\\" + child.Name
			if !child.IsDir {
				// Store full path by filename
				fileName := strings.ToLower(child.Name)
				fileMap[fileName] = append(fileMap[fileName], childPath)
			}
			if child.IsDir {
				traverse(childPath, child)
			}
		}
	}
	
	if root, exists := dirMap[rootDir]; exists {
		traverse(rootDir, root)
	}
	
	return fileMap
}

func interactiveMode(fileMap map[string][]string) {
	fmt.Println("\nInteractive file path checker")
	fmt.Println("Enter a full file path to check if it exists, or just a filename to search for it.")
	fmt.Println("Type 'exit' or 'quit' to exit.\n")
	
	// Open stdin as a new file descriptor for interactive reading
	tty, err := os.Open("CONIN$") // Windows console input
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening console: %v\n", err)
		return
	}
	defer tty.Close()
	
	reader := bufio.NewReader(tty)
	
	for {
		fmt.Print("> ")
		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
			break
		}
		
		input = strings.TrimSpace(input)
		
		if input == "" {
			continue
		}
		
		if strings.ToLower(input) == "exit" || strings.ToLower(input) == "quit" {
			fmt.Println("Goodbye!")
			break
		}
		
		// Check if input looks like a full path (contains backslash or forward slash)
		if strings.Contains(input, "\\") || strings.Contains(input, "/") {
			// Full path check
			normalizedInput := strings.ReplaceAll(input, "/", "\\")
			found := false
			
			// Check exact match
			for _, paths := range fileMap {
				for _, path := range paths {
					if strings.EqualFold(path, normalizedInput) {
						found = true
						break
					}
				}
				if found {
					break
				}
			}
			
			if found {
				fmt.Println("true")
			} else {
				fmt.Println("false")
			}
		} else {
			// Filename search
			fileName := strings.ToLower(input)
			if paths, exists := fileMap[fileName]; exists {
				fmt.Printf("Found %d occurrence(s):\n", len(paths))
				for _, path := range paths {
					fmt.Println("  " + path)
				}
			} else {
				fmt.Println("File not found")
			}
		}
	}
}
