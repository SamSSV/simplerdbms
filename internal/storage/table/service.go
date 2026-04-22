package table

import "simplerdbms/internal/storage"

type Service struct{}

func (s Service) CreateTable(dataDir, dbName string, req CreateRequest) (Descriptor, error) {
	return CreateTable(dataDir, dbName, req)
}

func (s Service) OpenTable(dataDir, dbName, tableName string) (Descriptor, error) {
	return OpenTable(dataDir, dbName, tableName)
}

func (s Service) ListTables(dataDir, dbName string) ([]Info, error) {
	return ListTables(dataDir, dbName)
}

func (s Service) DescribeTable(dataDir, dbName, tableName string) (storage.TableSchema, error) {
	return DescribeTable(dataDir, dbName, tableName)
}
