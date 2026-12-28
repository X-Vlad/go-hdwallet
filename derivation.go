package hdwallet

import (
	"fmt"
	"strconv"
	"strings"
)

// MaxIndex is the largest child index, hardened or not (2^31 - 1)
const MaxIndex = 0x7fffffff

// ParseDerivationPath parses a BIP44-style derivation path string
// Examples: "m/44'/60'/0'/0/0", "m/84'/0'/0'/0/0", "m/44'/501'/0'"
// Returns slice of path components and whether each is hardened
func ParseDerivationPath(path string) ([]PathComponent, error) {
	path = strings.TrimSpace(path)
	
	if !strings.HasPrefix(path, "m/") && !strings.HasPrefix(path, "M/") {
		return nil, fmt.Errorf("path must start with 'm/' or 'M/'")
	}
	
	path = path[2:] // Remove "m/"
	if path == "" {
		return []PathComponent{}, nil
	}
	
	parts := strings.Split(path, "/")
	components := make([]PathComponent, 0, len(parts))
	
	for i, part := range parts {
		if part == "" {
			// a trailing slash is harmless, a gap in the middle is a typo
			if i == len(parts)-1 {
				continue
			}
			return nil, fmt.Errorf("empty path component at position %d", i)
		}
		
		hardened := false
		if strings.HasSuffix(part, "'") || strings.HasSuffix(part, "h") || strings.HasSuffix(part, "H") {
			hardened = true
			part = part[:len(part)-1]
		}
		
		index, err := strconv.ParseUint(part, 10, 32)
		if err != nil {
			return nil, fmt.Errorf("invalid path component '%s': %w", part, err)
		}
		if index > MaxIndex {
			return nil, fmt.Errorf("path component %d is out of range (max %d)", index, MaxIndex)
		}
		
		components = append(components, PathComponent{
			Index:    uint32(index),
			Hardened: hardened,
		})
	}
	
	return components, nil
}

// PathComponent represents a single component in a derivation path
type PathComponent struct {
	Index    uint32
	Hardened bool
}

// Value returns the actual index value (with hardened offset if applicable)
func (p PathComponent) Value() uint32 {
	if p.Hardened {
		return p.Index + 0x80000000
	}
	return p.Index
}

// String returns the string representation of the component
func (p PathComponent) String() string {
	if p.Hardened {
		return fmt.Sprintf("%d'", p.Index)
	}
	return fmt.Sprintf("%d", p.Index)
}

// PathToString converts path components back to string
func PathToString(components []PathComponent) string {
	if len(components) == 0 {
		return "m"
	}
	
	parts := make([]string, len(components))
	for i, c := range components {
		parts[i] = c.String()
	}
	return "m/" + strings.Join(parts, "/")
}

// PathToIndexes converts path components to uint32 indexes (without hardened offset)
func PathToIndexes(components []PathComponent) []uint32 {
	indexes := make([]uint32, len(components))
	for i, c := range components {
		indexes[i] = c.Index
	}
	return indexes
}

// PathToValues converts path components to uint32 values (with hardened offset)
func PathToValues(components []PathComponent) []uint32 {
	values := make([]uint32, len(components))
	for i, c := range components {
		values[i] = c.Value()
	}
	return values
}
