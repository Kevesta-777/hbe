package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	wkhtmltopdf "github.com/SebastiaanKlippert/go-wkhtmltopdf"
)

func main() {

	ExampleNewPDFGenerator()
}

func ExampleNewPDFGenerator() {

	// Create new PDF generator
	pdfg, err := wkhtmltopdf.NewPDFGenerator()
	if err != nil {
		log.Fatal(err)
	}

	// Set global options

	pdfg.Dpi.Set(600)
	pdfg.NoCollate.Set(false)
	pdfg.PageSize.Set(wkhtmltopdf.PageSizeA4)
	pdfg.MarginBottom.Set(40)

	pdfg.Orientation.Set(wkhtmltopdf.OrientationPortrait)
	pdfg.Grayscale.Set(false)

	/*
		pdfg.Dpi.Set(300)
		pdfg.Orientation.Set(wkhtmltopdf.OrientationPortrait)
		pdfg.Grayscale.Set(false)
		pdfg.PageSize.Set(wkhtmltopdf.PageSizeA4)
	*/
	// Create a new input page from an URL
	//page := wkhtmltopdf.NewPage("https://godoc.org/github.com/SebastiaanKlippert/go-wkhtmltopdf")

	html := `
	<!doctype html>
	<html class="no-js" lang="en">
	  <head>
	    <meta charset="utf-8" />
	    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
	    <title>Booking confirmation #1584786 for test test</title>
	    <style type="text/css">
	    html, body { color:#333; font-size:14px; font-family:Helvetica, Arial, sans-serif; margin:0; }
	    body { padding:10px; }
	    main { margin:0 auto; width:800px; }
	    .logo { margin:0 0 20px 20px; }
	    h1 { font-size:2em; font-weight:100; margin:0 0 6px 20px; }
	    h3.title { border-bottom:1px solid #00ACEE; color:#00ACEE; font-size:1.2em; font-weight:600; line-height:1.4em; margin-bottom:1.4em; padding-bottom:0.2em; }
	    h3.title-ct { border-bottom:1px solid #FFC002; color:#00ACEE; font-size:1.2em; font-weight:600; line-height:1.4em; margin-bottom:1.4em; padding-bottom:0.2em; }
	    h3.title-tcon { border-bottom:1px solid #892B58; color:#00ACEE; font-size:1.2em; font-weight:600; line-height:1.4em; margin-bottom:1.4em; padding-bottom:0.2em; }
	    h3.title-ctm { border-bottom:1px solid #5D348B; color:#00ACEE; font-size:1.2em; font-weight:600; line-height:1.4em; margin-bottom:1.4em; padding-bottom:0.2em; }
	    h3.title-gt { border-bottom:1px solid #D3813E; color:#00ACEE; font-size:1.2em; font-weight:600; line-height:1.4em; margin-bottom:1.4em; padding-bottom:0.2em; }
	    h3.title-wts { border-bottom:1px solid #2D6625; color:#00ACEE; font-size:1.2em; font-weight:600; line-height:1.4em; margin-bottom:1.4em; padding-bottom:0.2em; }
	    h3.title-mta { border-bottom:1px solid #C84D93; color:#00ACEE; font-size:1.2em; font-weight:600; line-height:1.4em; margin-bottom:1.4em; padding-bottom:0.2em; }
	    .booking-summary { border:8px solid #00ACEE; padding:15px 25px; }
	    .booking-summary-ct { border:8px solid #FFC002; padding:15px 25px; }
	    .booking-summary-tcon { border:8px solid #892B58; padding:15px 25px; }
	    .booking-summary-ctm { border:8px solid #5D348B; padding:15px 25px; }
	    .booking-summary-gt { border:8px solid #D3813E; padding:15px 25px; }
	    .booking-summary-wts { border:8px solid #2D6625; padding:15px 25px; }
	    .booking-summary-mta { border:8px solid #C84D93; padding:15px 25px; }
	    table.details { margin:1em 0; }
	    table.details td { padding:0 0 20px; vertical-align:top; }
	    table.details td.label { color:#808080; padding-right:15px; }
	    table.details tr.highlight > td { border-bottom:1px solid #00ACEE; border-top:1px solid #00ACEE; padding-top:15px; padding-bottom:15px; }
	    table.details tr.highlight-ct > td { border-bottom:1px solid #FFC002; border-top:1px solid #FFC002; padding-top:15px; padding-bottom:15px; }
	    table.details tr.highlight-tcon > td { border-bottom:1px solid #892B58; border-top:1px solid #892B58; padding-top:15px; padding-bottom:15px; }
	    table.details tr.highlight-ctm > td { border-bottom:1px solid #5D348B; border-top:1px solid #5D348B; padding-top:15px; padding-bottom:15px; }
	    table.details tr.highlight-gt > td { border-bottom:1px solid #D3813E; border-top:1px solid #D3813E; padding-top:15px; padding-bottom:15px; }
	    table.details tr.highlight-wts > td { border-bottom:1px solid #2D6625; border-top:1px solid #2D6625; padding-top:15px; padding-bottom:15px; }
	    table.details tr.highlight-mta > td { border-bottom:1px solid #C84D93; border-top:1px solid #C84D93; padding-top:15px; padding-bottom:15px; }
	    table.details tr.highlight td td { padding-bottom:0 }
	    table.details tr.highlight-ct td td { padding-bottom:0 }
	    table.details tr.highlight-tcon td td { padding-bottom:0 }
	    table.details tr.highlight-ctm td td { padding-bottom:0 }
	    table.details tr.highlight-gt td td { padding-bottom:0 }
	    table.details tr.highlight-wts td td { padding-bottom:0 }
	    table.details tr.highlight-mta td td { padding-bottom:0 }
	    table.details td.notes { font-size:11px; line-height:12px; }
	    table.details td.notes p, table.details td.notes h4, table.details td.notes h5, table.details td.notes li { font-size:11px; line-height:12px; margin:0 0 6px; padding:0; }
	    table.details td.notes h4 { font-size:13px; line-height:13px; }
	    </style>
	  </head>
	  <body>
	    <main>
	          <div class="logo"><img src="https://s3-ap-southeast-2.amazonaws.com/content-room-res/sdcsdcsdc334fev.png" alt="Anything Else Travel" /></div>
	        <h1>Anything Else Travel - Travel Confirmation</h1>
	  <div class="booking-summary">
	    <h3 class="title">Thank you test test! We have confirmed the following hotel booking for you.</h3>
	    <table border="0" cellpadding="10" cellspacing="0" width="100%" class="details">
	      <tr>
	              </tr>
	            <tr>
	        <td class="label">Hotel Details:</td>
	        <td>Four Points by Sheraton Sydney, Darling Harbour | 161 Sussex Street </td>
	      </tr>
	                    <tr>
	          <td class="label" width="150">Your Reference No:</td>
	          <td>1584786</td>
	        </tr>
	        <tr><td>&nbsp;</td><td></td></tr>
	            <tr>
	        <td class="label">Stay Details:</td>
	        <td>
	            &bull; Check-in 26 Oct 2018 | Check-out 27 Oct 2018<br />
	            &bull; 1 Room<br />
	            &bull; You have booked a DOUBLE - KING/TWIN ROOM for 2 adults<br />
	            &bull; Room Only<br />
	        </td>
	      </tr>
	      <tr>
	        <td class="label">Guest Details:</td>
	        <td>
	                                                  <p style="margin-bottom:6px;margin-top:0">test test
	                         - 24234234234234
	                      </p>
	                                        <p style="margin-bottom:6px;margin-top:0">wefwef wefwef
	                      </p>
	                                      </td>
	      </tr>
	                  <tr>
	        <td colspan="2" class="notes">
	          <h4>Additional Hotel Information and Notes:</h4>
	        </td>
	      </tr>
	              <tr>
	        <td colspan="2" class="notes">
	          <br />
	        </td>
	      </tr>

	            <tr class="highlight">
	        <td colspan="2"><table border="0" cellpadding="0" cellspacing="0" width="100%">

	                    <tr>
	            <td class="label" width="150">Agent Details:</td>
	            <td>
	                                  Anything Else Travel<br />
	                                    Email: james@mctravelgroup.com<br />
	                                                      Phone: 0466531227<br />
	                                                                </td>
	          </tr>

	                    <tr>
	            <td colspan="2">
	              <br />
	              This booking is payable through .
	            </td>
	          </tr>

	        </table></td>
	      </tr>
	          </table>
	  </div>
	</main>
	  </body>
	</html>
  `

	pdfg.AddPage(wkhtmltopdf.NewPageReader(strings.NewReader(html)))

	// Set options for this page
	//page.FooterRight.Set("[page]")
	//page.FooterFontSize.Set(10)
	//page.Zoom.Set(95.50)

	// Add to document
	//pdfg.AddPage(page)

	// Create PDF document in internal buffer
	err = pdfg.Create()
	if err != nil {
		log.Fatal(err)
	}

	// Write buffer contents to file on disk
	err = pdfg.WriteFile("./simplesample.pdf")
	if err != nil {
		log.Fatal(err)
	}

	file, err1 := os.Create("./simplesample1.pdf")

	if err1 != nil {
		log.Fatal(err1)
	}

	file.Write(pdfg.Bytes())
	file.Sync()
	file.Close()

	fmt.Println("Done")
	// Output: Done
}
