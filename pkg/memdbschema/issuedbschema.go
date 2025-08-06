package memdbschema

import (
	"fmt"
	"reflect"

	"github.com/hashicorp/go-memdb"
)

type optionalStringSingleIndexer struct {
	Field string
}

// Ensure it implements the right interface
var _ memdb.SingleIndexer = (*optionalStringSingleIndexer)(nil)

// Used during data insertion
func (i *optionalStringSingleIndexer) FromObject(obj interface{}) (bool, []byte, error) {
	v := reflect.ValueOf(obj)
	val := reflect.Indirect(v).FieldByName(i.Field)

	if !val.IsValid() || val.Kind() != reflect.String || val.String() == "" {
		// Instead of skipping, return a fixed placeholder
		return true, []byte("~nil~"), nil
	}

	return true, []byte(val.String()), nil
}

func (i *optionalStringSingleIndexer) FromArgs(args ...interface{}) ([]byte, error) {
	if len(args) != 1 {
		return nil, fmt.Errorf("expected 1 argument for FromArgs, got %d", len(args))
	}

	s, ok := args[0].(string)
	if !ok {
		return nil, fmt.Errorf("expected string argument, got %T", args[0])
	}

	if s == "" {
		// Return the same placeholder when searching for "no assignee"
		return []byte("~nil~"), nil
	}

	return []byte(s), nil
}

var IssueSchema = &memdb.TableSchema{
	Name: "issue",
	Indexes: map[string]*memdb.IndexSchema{
		"id": {
			Name:    "id",
			Unique:  true,
			Indexer: &memdb.StringFieldIndex{Field: "IssueId"},
		},
		"projectid": {
			Name:    "projectid",
			Unique:  false,
			Indexer: &memdb.StringFieldIndex{Field: "ProjectId"},
		},
		"assigneeid": {
			Name:    "assigneeid",
			Unique:  false,
			Indexer: &optionalStringSingleIndexer{Field: "AssigneeId"}, // Use our custom indexer
		},
	},
}
