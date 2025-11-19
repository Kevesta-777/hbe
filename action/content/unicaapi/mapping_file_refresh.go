package unicaapi

import (
	"fmt"
	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
	"io"
	"log"
	"os"
)

const (
	LocalMappingFileName string = "hotelprovidermapping_tmp.csv"
)

func (m *UnicaApiContentAction) MappingFileRefresh(filePath string) {

	// download local file
	m.DownloadMappingFile(filePath)

	return

	/*
		// import file

		err := m.CommonRepository.ImportFile(
			"./hotelprovidermapping_tmp.csv",
			",",
			"\"",
			"tmp_hotelprovidermapping",
			[]string{"unica_id", "provider_hotel_id", "provider_family", "modified_at", "channel_ids", "provider_location_code"})

		if err != nil {
			log.Fatal("m.ImportFile", err)
		}

		//return

		// truncate tmp mapping table

		err = m.CommonRepository.TruncateTable("hotelprovidermapping_tmp")

		if err != nil {
			log.Fatal("m.CommonRepository.TruncateTable hotelprovidermapping_tmp", err)
		}

		// step 1
		m.HotelProviderMappingRepository.PopulateHotelProviderMappingTmp_Step1()

		// step 2.1
		m.HotelProviderMappingRepository.PopulateHotelProviderMappingTmp_Step2_1()

		// step 2.2
		m.HotelProviderMappingRepository.PopulateHotelProviderMappingTmp_Step2_2()

		// step 2.3
		m.HotelProviderMappingRepository.PopulateHotelProviderMappingTmp_Step2_3()

		// step 3
		m.HotelProviderMappingRepository.PopulateHotelProviderMappingTmp_Step3()

		// step 4
		m.HotelProviderMappingRepository.PopulateHotelProviderMappingTmp_Step4()

		// step 5.1
		m.HotelProviderMappingRepository.PopulateHotelProviderMappingTmp_Step5_1()

		// step 5.2
		m.HotelProviderMappingRepository.PopulateHotelProviderMappingTmp_Step5_2()

		// step 6
		m.HotelProviderMappingRepository.PopulateHotelProviderMappingTmp_Step6()

		// step 7
		m.HotelProviderMappingRepository.UpdateMissingBookingProviderHotelIds()

		return

	*/

	/*
		// deploy table

		tablesToDeploy := []*repository.DeployTable{
			{LiveName: "hotelprovidermapping", TmpName: "hotelprovidermapping_tmp", BackupName: "hotelprovidermapping_b_20240513"},
		}
		m.CommonRepository.DeployTables(tablesToDeploy)

		// restore tmp table
		m.CommonRepository.CloneTable("hotelprovidermapping", "hotelprovidermapping_tmp")

		return

	*/

	/*
		file, err := os.Open("./hotelprovidermapping_tmp.csv")

		if err != nil {
			log.Fatal(err)
		}

		m.CommonRepository.TruncateTable("tmp_hotelprovidermapping")
		m.CommonRepository.ImportTableData(
			file,
			"tmp_hotelprovidermapping",
			[]string{"unica_id", "provider_hotel_id", "provider_family"},
			",",
			"\"")

	*/

	//m.CommonRepository.CloneTable("hotelprovidermapping", "hotelprovidermapping_tmp")

	return

	// download file into a local tmp file
	localFileName := m.DownloadMappingFile(filePath)

	localFile, err := os.Open(localFileName)
	if err != nil {
		log.Fatal("Opening file name", localFileName, err)
	}

	defer localFile.Close()

	/*

		tablesToDeploy := []*repository.DeployTable{
			{LiveName:"hotelprovidermapping", TmpName:"hotelprovidermapping_tmp", BackupName:"hotelprovidermapping_b_20210712"},
		}

		m.CommonRepository.DeployTables(tablesToDeploy)

	*/
}

/*
func (m *UnicaApiContentAction) ImportFile(filePath, delimiter, quote, tableName string, fields []string) error {

	file, err := os.Open(filePath)

	if err != nil {
		return err
	}

	err = m.CommonRepository.TruncateTable(tableName)

	if err != nil {
		return err
	}

	m.CommonRepository.ImportTableData(
		file,
		tableName,
		fields,
		delimiter,
		quote)

	return nil
}

*/

func (m *UnicaApiContentAction) DownloadMappingFile(filePath string) string {

	localFileName := "./" + LocalMappingFileName

	// remove existing file
	os.Remove(localFileName)

	user, pass, remote, port := m.GetUnicaFTPSettings()

	// get host public key
	//hostKey := getHostKey(remote)

	config := &ssh.ClientConfig{
		User: user,
		Auth: []ssh.AuthMethod{
			ssh.Password(pass),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		//HostKeyCallback: ssh.FixedHostKey(hostKey),
	}

	// connect
	conn, err := ssh.Dial("tcp", remote+port, config)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	// create new SFTP client
	client, err := sftp.NewClient(conn)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// create destination file
	dstFile, err := os.Create(localFileName)
	if err != nil {
		log.Fatal(err)
	}

	// open source file
	srcFile, err := client.Open(filePath)
	if err != nil {
		log.Fatal(err)
	}

	// copy source file to destination file
	bytes, err := io.Copy(dstFile, srcFile)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d bytes copied\n", bytes)

	// flush in-memory copy
	err = dstFile.Sync()
	if err != nil {
		log.Fatal(err)
	}

	dstFile.Close()

	localFile, err := os.Open(localFileName)
	if err != nil {
		log.Fatal("Opening file name", localFileName, err)
	}

	defer localFile.Close()

	return localFileName
}
