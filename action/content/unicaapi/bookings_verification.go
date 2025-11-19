package unicaapi

import (
	"bufio"
	"bytes"
	"encoding/csv"
	"fmt"
	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
	"io"
	"log"
	"os"
	"path/filepath"
	"roomres/model/unicaapi"
	"roomres/utils"
	"strings"
	"time"
)

func (m *UnicaApiContentAction) CreateTableWriter(writer io.Writer) *utils.TableWriter {

	headers := []string{"UnicaId", "BookingReferenceId", "BookingClientName", "ProviderName", "ProviderHotelId", "CheckInDate", "CheckOutDate"}

	tableWriter, err := utils.NewTableWriter(headers, "", csv.NewWriter(writer))

	if err != nil {
		log.Fatal("CreateTableWriter ", err)
	}

	return tableWriter
}

func (m *UnicaApiContentAction) SendBookingVerificationFileNotification(filePath string) {

	response, err := m.UnicaApiClientAction.BookingVerificationTrigger(&unicaapi.BookingVerificationRequest{FTPFilePath: filePath})

	fmt.Println(response, err)
}

func (m *UnicaApiContentAction) SubmitBookingVerification() {

	var buf bytes.Buffer

	tableWriter := m.CreateTableWriter(&buf)

	// populate bookings.provider_hotel_id field
	m.HotelProviderMappingRepository.UpdateMissingBookingProviderHotelIds()

	items := m.BookingRepository.ListBookingVerificationReport(time.Now().UTC().AddDate(0, 0, -1), utils.GetCurrentLocalCompanyTime())

	for _, item := range items {

		tableWriter.SetCurrentValue("UnicaId", func() string {
			if item.UnicaId.Valid {
				return fmt.Sprintf("%d", item.UnicaId.Int64)
			}
			return ""
		}())

		tableWriter.SetCurrentValue("BookingReferenceId", item.BookingReferenceId)
		tableWriter.SetCurrentValue("BookingClientName", item.BookingClientName)
		tableWriter.SetCurrentValue("ProviderName", item.ProviderName)

		tableWriter.SetCurrentValue("ProviderHotelId", func() string {
			if item.ProviderHotelId.Valid {
				return item.ProviderHotelId.String
			}
			return ""
		}())

		tableWriter.SetCurrentValue("CheckInDate", item.CheckInDate)
		tableWriter.SetCurrentValue("CheckOutDate", item.CheckOutDate)

		tableWriter.WriteCurrent()
	}

	tableWriter.Flush()

	filePath := m.UploadBookingVerificationFile(bytes.NewReader(buf.Bytes()))

	fmt.Println(filePath)

	response, err := m.UnicaApiClientAction.BookingVerificationTrigger(&unicaapi.BookingVerificationRequest{FTPFilePath: filePath})

	fmt.Println(response, err)
}

func (m *UnicaApiContentAction) GetUnicaFTPSettings() (user, pass, remote, port string) {

	/*
		user = "roomres"
		pass = "v9y+kCbC"
		remote = "prod-unica-sftp.vervotech.com"
		port = ":22"

	*/

	user = "roomres"
	pass = "EPAZuhuFe~S8"
	remote = "sftp.mapping.vervotech.com"
	port = ":22"

	return
}

func (m *UnicaApiContentAction) UploadBookingVerificationFile(reader io.Reader) string {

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

	subFolder := time.Now().UTC().Format("012006")
	folder := fmt.Sprintf("/ftp/VeriifyMappings/%s", subFolder)
	fileName := fmt.Sprintf("%s.csv", time.Now().UTC().Format("02012006"))
	fullFileNamePath := fmt.Sprintf("%s/%s", folder, fileName)
	fullFileNamePathToTrigger := fmt.Sprintf("VeriifyMappings/%s/%s", subFolder, fileName)

	{
		err := client.MkdirAll(folder)
		if err != nil {
			log.Fatal("mk new folder ", err)
		}
	}

	// create destination file
	dstFile, err := client.Create(fmt.Sprintf(".%s", fullFileNamePath))
	if err != nil {
		log.Fatal("make file", err)
	}
	defer dstFile.Close()

	// copy source file to destination file
	bytes, err := io.Copy(dstFile, reader)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d bytes copied\n", bytes)

	return fullFileNamePathToTrigger
}

func (m *UnicaApiContentAction) GetHostKey(host string) ssh.PublicKey {
	// parse OpenSSH known_hosts file
	// ssh or use ssh-keyscan to get initial key
	file, err := os.Open(filepath.Join(os.Getenv("HOME"), ".ssh", "known_hosts"))
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var hostKey ssh.PublicKey
	for scanner.Scan() {
		fields := strings.Split(scanner.Text(), " ")
		if len(fields) != 3 {
			continue
		}
		if strings.Contains(fields[0], host) {
			var err error
			hostKey, _, _, _, err = ssh.ParseAuthorizedKey(scanner.Bytes())
			if err != nil {
				log.Fatalf("error parsing %q: %v", fields[2], err)
			}
			break
		}
	}

	if hostKey == nil {
		log.Fatalf("no hostkey found for %s", host)
	}

	return hostKey
}
