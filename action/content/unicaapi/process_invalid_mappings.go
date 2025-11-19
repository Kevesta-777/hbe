package unicaapi

import (
	"database/sql"
	"encoding/csv"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"roomres/model/unicaapi"
	"roomres/repository"
	"roomres/utils"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

type NullString sql.NullString

var IsoLayout string = "02012006"

type remoteFiles struct {
	FileName   string
	FolderName string
	ModTime    string
}

type ProviderSummary struct {
	Id   int
	Name string
}

func ConvertToDate(value string) (time.Time, error) {

	items := strings.Split(value, "T")

	return time.Parse(IsoLayout, items[0])
}

func (m *UnicaApiContentAction) getProviderId(providerArray []*ProviderSummary, name string) int {
	// get a provider from provider list
	for _, provider := range providerArray {

		if provider.Name == name {
			return provider.Id
		} else {
			continue
		}
	}
	return 0
}

func listFiles(sc sftp.Client, remoteDir string) (theFiles []remoteFiles, err error) {

	folders, err := sc.ReadDir(remoteDir)
	if err != nil {
		return theFiles, fmt.Errorf("Unable to folder list root dir: %v", err)
	}

	for _, dir := range folders {
		subFolder := fmt.Sprintf("/ftp/VeriifyMappings/%s/", dir.Name())
		files, err := sc.ReadDir(subFolder)
		if err != nil {
			return theFiles, fmt.Errorf("Unable to file list sub dir: %v", err)
		}
		for _, f := range files {
			var name, modTime string
			if !strings.Contains(f.Name(), "_Result.csv") {
				continue
			}
			name = f.Name()
			modTime = f.ModTime().Format("2006-01-02 15:04:05")

			if f.IsDir() {
				name = name + "/"
				modTime = ""
			}

			theFiles = append(theFiles, remoteFiles{
				FileName:   name,
				FolderName: subFolder,
				ModTime:    modTime,
			})
		}
	}

	return theFiles, nil
}

func (m *UnicaApiContentAction) DownloadVerifiedBookings(path, filename string, sc sftp.Client) {

	verifiedBookingFile := m.DownloadVerifiedBookingFile(path, filename, sc)
	fmt.Println("filename:", filename, m.VerificationBookingRepository.IsExistVerifiedFile(filename))
	if m.VerificationBookingRepository.IsExistVerifiedFile(filename) {
		return
	}

	m.SaveVerifiedBookingFile(verifiedBookingFile)

	return
}

func (m *UnicaApiContentAction) SaveVerifiedBookingFile(verifiedBookingFile *unicaapi.VerifiedBookingFile) {
	verifiedFile := &repository.VerifiedFile{
		Filename:  verifiedBookingFile.Filename,
		CreatedAt: time.Now(),
	}
	m.VerificationBookingRepository.SaveVerifiedFile(verifiedFile)

	for _, booking := range verifiedBookingFile.VerifiedBookings {
		verifiedBooking := &repository.VerifiedBooking{
			UnicaId:          booking.UnicaId,
			BookingRef:       booking.BookingRef,
			ProviderId:       booking.ProviderId,
			ProviderHotelId:  booking.ProviderHotelId,
			CheckIn:          booking.CheckIn,
			CheckOut:         booking.CheckOut,
			IsCorrectMapping: booking.IsCorrectMapping,
			RrVerified:       booking.RrVerified,
			Comment:          booking.Comment,
			CreatedAt:        booking.CreatedAt,
		}
		m.VerificationBookingRepository.SaveVerifiedBooking(verifiedBooking)
	}
}

func (m *UnicaApiContentAction) DownloadVerifiedBookingFile(path, filename string, sc sftp.Client) *unicaapi.VerifiedBookingFile {

	verifiedBookings := []*unicaapi.VerifiedBooking{}

	// pull all providers
	providerArray := []*ProviderSummary{}
	providers := m.ProviderRepository.List()
	for _, provider := range providers {
		if provider.MappingProviderName.String != "" {
			providerArray = append(providerArray, &ProviderSummary{
				Id:   provider.Id,
				Name: provider.MappingProviderName.String,
			})
		}
	}

	filePath := fmt.Sprintf("%s%s", path, filename)

	in, err := sc.Open(filePath)
	if err != nil {
		log.Fatal(err)
	}
	defer in.Close()

	reader := csv.NewReader(in)
	reader.Comma = ','

	tableReader := utils.NewTableReader(0, reader)

	for tableReader.Read() {
		verifiedBooking := &unicaapi.VerifiedBooking{}
		verifiedBooking.UnicaId, err = strconv.Atoi(tableReader.GetValue("UnicaId"))
		if err != nil {
			log.Fatal(err)
		}
		verifiedBooking.BookingRef = tableReader.GetValue("BookingReferenceId")
		verifiedBooking.ProviderId = m.getProviderId(providerArray, tableReader.GetValue("ProviderName"))
		verifiedBooking.ProviderHotelId = tableReader.GetValue("ProviderHotelId")
		verifiedBooking.CheckIn, err = ConvertToDate(tableReader.GetValue("CheckInDate"))
		if err != nil {
			log.Fatal(err)
		}
		verifiedBooking.CheckOut, err = ConvertToDate(tableReader.GetValue("CheckOutDate"))
		if err != nil {
			log.Fatal(err)
		}
		verifiedBooking.IsCorrectMapping, err = strconv.ParseBool(tableReader.GetValue("IsCorrectMapping"))
		if err != nil {
			log.Fatal(err)
		}
		if verifiedBooking.IsCorrectMapping {
			verifiedBooking.RrVerified = true
		} else {
			verifiedBooking.RrVerified = false
		}
		_, valid := tableReader.CheckValue("Comment")
		if valid {
			verifiedBooking.Comment = tableReader.GetValue("Comment")
		} else {
			verifiedBooking.Comment = ""
		}

		verifiedBooking.CreatedAt = time.Now()

		verifiedBookings = append(verifiedBookings, verifiedBooking)
	}
	return &unicaapi.VerifiedBookingFile{
		Filename:         filename,
		VerifiedBookings: verifiedBookings,
	}
}

func (m *UnicaApiContentAction) ListVerifiedBookingFilesToDownload() {

	// get all files in a folder
	rootFolder := "/ftp/VeriifyMappings/"

	// connect to remote sftp server
	user, pass, remote, port := m.GetUnicaFTPSettings()

	config := &ssh.ClientConfig{
		User: user,
		Auth: []ssh.AuthMethod{
			ssh.Password(pass),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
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

	// List files in the root directory .
	theFiles, err := listFiles(*client, rootFolder)
	if err != nil {
		log.Fatalf("failed to list files in .: %v", err)
	}

	log.Printf("Found Files in . Files")
	// Output each file name and size in bytes

	for _, theFile := range theFiles {
		log.Printf("%s %s", theFile.FolderName, theFile.FileName)
		m.DownloadVerifiedBookings(theFile.FolderName, theFile.FileName, *client)
	}

	return
}
