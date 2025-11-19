package repository

import (
	"bytes"
	"fmt"
	"github.com/jinzhu/gorm"
	"io"
	"os"
	"os/exec"
	"regexp"
	"roomres/utils"
)

type DeployTable struct {
	TmpName    string
	LiveName   string
	BackupName string
}

type ICommonRepository interface {
	GenerateTableDDL(tableName string) string
	GenerateTableDDLTrn(db *gorm.DB, tableName string) string
	ListTableSequences(tableName string) []string
	ListTableSequencesTrn(db *gorm.DB, tableName string) []string
	ListTableIndexesTrn(db *gorm.DB, tableName string) []string
	RenameTable(oldTableName, newTableName string)
	RenameTableTrn(db *gorm.DB, oldTableName, newTableName string) error

	DeployTables(deployTables []*DeployTable)
	RollbackTables(deployTables []*DeployTable)

	CloneTable(originalTableName, cloneTableName string) error
	ImportFile(filePath, delimiter, quote, nullValue, tableName string, fields []string) error
	ImportTableData(reader io.Reader, tableName string, fieldNames []string, delimiter, quote, nullValue string)
	TruncateTable(tableName string) error
	DropTable(tableName string) error
}

type CommonRepository struct {
	BaseRepository
}

func NewCommonRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *CommonRepository {

	rep := &CommonRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *CommonRepository) ListTableSequences(tableName string) []string {

	ormDb := m.GetConnection()

	return m.ListTableSequencesTrn(ormDb, tableName)
}

func (m *CommonRepository) ListTableSequencesTrn(db *gorm.DB, tableName string) []string {

	type Sequence struct {
		SequenceName string `gorm:"column:sequence_name"`
	}

	var sequences []*Sequence

	//db.Raw(`SELECT COALESCE(sequence_name, '') as sequence_name FROM rr_get_table_sequences(?)`, tableName).Find(&sequences)

	db.Raw(
		`
		SELECT
			COALESCE(a.sequence_name, '') as sequence_name
		FROM
	    (
		SELECT regexp_replace(column_default, ?, '\1') AS sequence_name
		FROM information_schema.columns
		WHERE table_name = ?
		ORDER BY ordinal_position LIMIT 1
            ) a
		`, "nextval\\('\"?(.*)\"?'(.*)", tableName).Find(&sequences)

	var sequenceNames []string

	for _, sequence := range sequences {

		if sequence.SequenceName == "" {
			continue
		}

		sequenceNames = append(sequenceNames, sequence.SequenceName)

		//fmt.Println("sequence.SequenceName", sequence.SequenceName)
	}

	return sequenceNames
}

func (m *CommonRepository) TruncateTable(tableName string) error {

	ormDb := m.GetConnection()

	err := ormDb.Exec("TRUNCATE TABLE " + tableName)

	return err.Error
}

func (m *CommonRepository) DropTable(tableName string) error {

	ormDb := m.GetConnection()

	err := ormDb.Exec("DROP TABLE " + tableName)

	return err.Error
}

func (m *CommonRepository) CloneTable(originalTableName, cloneTableName string) error {

	ddl := m.GenerateTableDDLUnderGivenTableName(originalTableName, cloneTableName)

	ormDb := m.GetConnection()

	//fmt.Println(ddl)

	return ormDb.Exec(ddl).Error
}

func (m *CommonRepository) GenerateTableDDLUnderGivenTableName(tableName, givenTableName string) string {

	// a proper implementaton should be by index name etc and then replace them in script

	ddlSql := m.GenerateTableDDL(tableName)

	return utils.MultiReplace(ddlSql, tableName, givenTableName)
}

func (m *CommonRepository) GenerateTableDDL(tableName string) string {

	ormDb := m.GetConnection()

	return m.GenerateTableDDLTrn(ormDb, tableName)
}

func (m *CommonRepository) GenerateTableDDLTrn(db *gorm.DB, tableName string) string {

	sequenceNames := m.ListTableSequencesTrn(db, tableName)

	args := []string{}

	args = append(args, "-h", m.RepositoryFactory.ConnectionSettings.Host)

	args = append(args, "-U", m.RepositoryFactory.ConnectionSettings.UserName)

	args = append(args, "--dbname", m.RepositoryFactory.ConnectionSettings.DatabaseName)

	args = append(args, "-s", "-O", "-x")

	for _, sequenceName := range sequenceNames {
		args = append(args, "-t", sequenceName)
	}

	args = append(args, "-t", tableName)

	cmd := exec.Command("pg_dump", args...)

	var out bytes.Buffer
	cmd.Stdout = &out

	err := cmd.Run()
	if err != nil {
		fmt.Println("error ", err, args)
	}

	var strDdl = out.String()

	{
		re := regexp.MustCompile(`[^ ]SET (.*);`)
		strDdl = string(re.ReplaceAll([]byte(strDdl), []byte("")))
	}

	{
		re := regexp.MustCompile(`SELECT pg_catalog\.(.*)`)
		strDdl = string(re.ReplaceAll([]byte(strDdl), []byte("")))
	}

	return strDdl
}

func (m *CommonRepository) ImportFile(filePath, delimiter, quote, nullValue, tableName string, fields []string) error {

	file, err := os.Open(filePath)

	if err != nil {
		return err
	}

	err = m.TruncateTable(tableName)

	if err != nil {
		return err
	}

	m.ImportTableData(
		file,
		tableName,
		fields,
		delimiter,
		quote,
		nullValue)

	return nil
}

func (m *CommonRepository) ImportTableData(reader io.Reader, tableName string, fieldNames []string, delimiter, quote, nullValue string) {

	args := []string{}

	args = append(args, "-h", m.RepositoryFactory.ConnectionSettings.Host)
	args = append(args, "-d", m.RepositoryFactory.ConnectionSettings.DatabaseName)
	args = append(args, "-U", m.RepositoryFactory.ConnectionSettings.UserName)
	args = append(args, "-p", m.RepositoryFactory.ConnectionSettings.Port)

	var copyComandText bytes.Buffer

	copyComandText.WriteString("COPY ")
	copyComandText.WriteString(tableName)

	if len(fieldNames) > 0 {

		copyComandText.WriteString("(")

		for i, fieldName := range fieldNames {
			copyComandText.WriteString(fieldName)

			if i < len(fieldNames)-1 {
				copyComandText.WriteString(",")
			}
		}

		copyComandText.WriteString(")")
	}

	copyComandText.WriteString(" FROM stdin WITH delimiter ")
	copyComandText.WriteString(fmt.Sprintf("'%s'", delimiter))
	copyComandText.WriteString(" quote ")
	copyComandText.WriteString(fmt.Sprintf("'%s'", quote))
	copyComandText.WriteString(fmt.Sprintf(" NULL AS '%s' csv header", nullValue))

	//args = append(args, "-c", fmt.Sprintf("\"%s\"", copyComandText.String()))
	args = append(args, "-c", copyComandText.String())

	//fmt.Println("qqq", copyComandText)

	cmd := exec.Command("psql", args...)
	cmd.Stdin = reader

	var out bytes.Buffer
	var outErr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &outErr

	err := cmd.Run()
	if err != nil {
		fmt.Println("error ", err, args)
		fmt.Println("error ", outErr.String())
	}

	fmt.Println(out.String())
}

func (m *CommonRepository) ListTableIndexesTrn(db *gorm.DB, tableName string) []string {

	type Index struct {
		IndexName string `gorm:"column:index_name"`
	}

	var indexes []*Index

	//db.Raw(`SELECT index_name FROM rr_get_table_indices(?)`, tableName).Find(&indexes)

	db.Raw(`select indexname as index_name from pg_indexes where tablename = ?`, tableName).Find(&indexes)

	var indexNames []string

	for _, index := range indexes {

		if index.IndexName == "" {
			continue
		}

		indexNames = append(indexNames, index.IndexName)

		//fmt.Println("index.IndexName", index.IndexName)
	}

	return indexNames
}

func (m *CommonRepository) RenameTable(oldTableName, newTableName string) {

	ormDb := m.GetConnection()

	trn := ormDb.Begin()

	err := m.RenameTableTrn(trn, oldTableName, newTableName)

	if err != nil {
		trn.Rollback()

		fmt.Println("RenameTable Error ", err)
	}

	trn.Commit()
}

func (m *CommonRepository) RenameTableTrn(db *gorm.DB, oldTableName, newTableName string) error {

	indexNames := m.ListTableIndexesTrn(db, oldTableName)

	for _, indexName := range indexNames {

		newIndexName := utils.MultiReplace(indexName, oldTableName, newTableName)

		errDb := db.Exec(fmt.Sprintf(`ALTER INDEX IF EXISTS %s RENAME TO %s`, indexName, newIndexName))

		if errDb.Error != nil {
			return errDb.Error
		}
	}

	sequenceNames := m.ListTableSequencesTrn(db, oldTableName)

	for _, sequenceName := range sequenceNames {

		newSequenceName := utils.MultiReplace(sequenceName, oldTableName, newTableName)

		errDb := db.Exec(fmt.Sprintf(`ALTER SEQUENCE IF EXISTS %s RENAME TO %s`, sequenceName, newSequenceName))

		if errDb.Error != nil {
			return errDb.Error
		}
	}

	errDb := db.Exec(fmt.Sprintf(`ALTER TABLE %s RENAME TO %s`, oldTableName, newTableName))

	if errDb.Error != nil {
		return errDb.Error
	}

	return nil
}

func (m *CommonRepository) DeployTables(deployTables []*DeployTable) {

	ormDb := m.GetConnection()

	trn := ormDb.Begin()

	var err error

	for _, table := range deployTables {

		err = m.RenameTableTrn(trn, table.LiveName, table.BackupName)

		if err != nil {
			fmt.Println("DeployTables - backup - ", table.LiveName, table.BackupName, err)
			trn.Rollback()
			return
		}

		err = m.RenameTableTrn(trn, table.TmpName, table.LiveName)

		if err != nil {
			fmt.Println("DeployTables - live - ", table.TmpName, table.LiveName, err)
			trn.Rollback()
			return
		}
	}

	trn.Commit()
}

func (m *CommonRepository) RollbackTables(deployTables []*DeployTable) {

	ormDb := m.GetConnection()

	trn := ormDb.Begin()

	var err error

	for _, table := range deployTables {

		err = m.RenameTableTrn(trn, table.LiveName, table.TmpName)

		if err != nil {
			fmt.Println("RollbackTables - tmp - ", table.LiveName, table.TmpName, err)
			trn.Rollback()
			return
		}

		err = m.RenameTableTrn(trn, table.BackupName, table.LiveName)

		if err != nil {
			fmt.Println("RollbackTables - live - ", table.BackupName, table.LiveName, err)
			trn.Rollback()
			return
		}
	}

	trn.Commit()
}
