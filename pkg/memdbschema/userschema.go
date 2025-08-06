package memdbschema

import (
	"github.com/hashicorp/go-memdb"
)

var UserSchema = &memdb.TableSchema{
	Name: "user", //table name
	Indexes: map[string]*memdb.IndexSchema{
		"id": {
			Name:    "id",
			Unique:  true,
			Indexer: &memdb.StringFieldIndex{Field: "UserId"},
			
		},
		"email": {
			Name:    "email",
			Unique:  true,
			Indexer: &memdb.StringFieldIndex{Field: "EmailAddress"},
		},
	},
}
