// Package configfile decodes authored configuration files (scenes, rooms): YAML or JSON chosen by file
// extension, with a required `version` field and a chain of migrations that upgrade older files in
// memory. Files are never rewritten.
package configfile
