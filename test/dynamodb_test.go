package test

import (
	"testing"

	_ "github.com/go-sql-driver/mysql"
	"github.com/stretchr/testify/assert"
)

func TestNewDynamodbContainer(t *testing.T) {
	options := LoadDynamodbOptions()
	container, err := NewDynamodbContainer(options)
	assert.NoError(t, err, "dynamodb handle should be created.")

	err = container.Start()
	assert.NoError(t, err)

	ddb := options.NewClient()
	assert.NotNil(t, ddb)

	err = container.Teardown()
	assert.NoError(t, err)
}
