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
	flag.Parse()
	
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
