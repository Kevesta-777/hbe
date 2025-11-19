package resource

import "html/template"

const ClientQuoteInviteTemplate string = `
<!doctype html>
<html class="no-js" lang="en">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <script src="https://cdn.logwork.com/widget/currency_converter.js"></script>

    <title>Room-Res</title>
    <style type="text/css">
    html, body, p { color:#333; font-size:16px; font-family:Helvetica, Arial, sans-serif; margin:0; line-height: 1.5;}
    .container { 
      margin: 0 auto;
      width: 960px;
      max-width: 100%;
      box-sizing: border-box;
    }    
    .logo-section img {
      height: 80px;
    }
    .hero-section {
      height: 600px;
      background-repeat: no-repeat;
      background-size: cover;
      padding-top: 400px;
      box-sizing: border-box;
    }
    .hero-section img, .footer-section img {
      width: 100%;
      max-height: 600px;
      object-fit: cover;
    }
    .hero-section .hero-text {
      text-align: center;
      width: 100%;
      color: white;
    }

    .hero-text .header {
      font-size: 36px;
      font-weight: 600;
      line-height: 1.5;
    }

    .hero-text .body {
      font-size: 28px;
      line-height: 1.5;
    }

    .section1 .title {
      text-align: center;
      font-size: 42px;
      font-weight: 600;
      line-height: 1.3;
      margin-bottom: 20px;
    }

    .section2 .title {
      text-align: center;
      font-size: 24px;
      font-weight: 600;
      line-height: 1.3;
      margin-bottom: 30px;
    }

    .section3 .title {
      font-size: 24px;
      font-weight: 600;
      line-height: 1.3;
      margin-bottom: 20px;
    }
    .section3 .item {
      padding: 10px 0;
    }
    .section3 .item-header {
      font-weight: 600;
    }
    .section4 .two-columns {
      column-count: 2;
      column-gap: 40px;
      margin-top: 30px;
    }
    .section4 .two-columns .header {
      font-size: 24px;
      font-weight: 600;
      line-height: 1.3;
      margin-bottom: 20px;
    }
    .section4 .two-columns .item {
      padding: 3px 0;
    }

    .section5 .header {
      margin-bottom: 30px;
    }
    
    .divider {
      border-top: 1px dashed #00acee;
      margin: 30px 0;
    }
    .room-res-link {
      background: #8fc93a;
      font: 300 16px/22px "Roboto",sans-serif;
      color: #fff;
      padding: 0 20px;
      height: 38px;
      line-height: 38px;
      display: inline-block;
      text-align: center;
      white-space: nowrap;
      cursor: pointer;
      border: none;
      border-radius: 5px;
      text-decoration: none;
      margin: 20px 0;
    }
    .widgets {
    }
    .smart-traveller-link {
      width: 300px;
      height: 100px;
      object-fit: cover;
    }
    .activities {
    }
    .activity-card {
      text-align: center;
      width: 550px;
      max-width: 100%;
      margin: 20px auto;
      background: #efefef;
      border-radius: 10px;
      overflow: hidden;
    }
    .activity-card .title {
      height: 80px;
      width: 100%;
      background: #00acee;
      color: white;
      font-size: 24px;
      font-weight: 600;
      line-height: 80px;
      margin-bottom: 0;
    }
    .activity-card img {
      height: 400px;
      width: 100%;    
      object-fit: cover;
    }
    .activity-card .body {
      padding: 20px;
    }
    .activity-card .body .sub-title {
      font-size: 20px;
      font-weight: 500;
      margin-bottom: 20px;
    }
    .content{
      color:black;
    }
    </style>
  </head>
  <body>
    <div style="color:#333;font-size:16px;font-family:Helvetica, Arial,sans-serif; margin:0;line-height: 1.5;">
      <div class="logo-section container">
        <img src="{{ .AgencyLogo }}"/>
      </div>
      <div class="hero-section" style="background-image: url({{ .DestinationDetail.HeaderImage }});">
        <div class="hero-text">
          <div class="header">Get Ready for Your Adventure in {{ .DestinationDetail.DisplayName }}:</div>
          <div class="body">Your personal guide to the must-see attractions and local insights</div>
        </div>
      </div>
      <div class="container" style="padding:30px;">
        <div class="section1">
          <div class="title">{{ .DestinationDetail.SectionOne.Header }}</div>
          <p>{{ .DestinationDetail.SectionOne.Body | html }}</p>
        </div>
        <div class="divider"></div>
        <div class="section2">
          <div class="title">{{ .DestinationDetail.SectionTwo.Header }}</div>
          <p>{{ .DestinationDetail.SectionTwo.Body | html }}</p>
          <div class="activities">
          {{ range $i, $activity := .Activities }}
            <a href="{{ $.Url }}" style="text-decoration:none" target="_blank">
              <div class="activity-card">
                <div class="title">{{ $activity.Name }}</div>
                <img src="{{ $activity.Image }}"/>
                <div class="body content">
                  <div class="sub-title">{{ $activity.ContentName }}</div>
                  <div class="description">{{ $activity.Summary | html }}</div>
                </div>
              </div>
            </a>
          {{ end }}
          </div>
          <center><a href="{{ .Url }}" target="_blank" class="room-res-link">Click to see info and prices on all of these activities and more</a></center>
        </div>
        <div class="divider"></div>
        <div class="section3">
          <div class="title">{{ .DestinationDetail.SectionThree.Header }}</div>
          <p>{{ .DestinationDetail.SectionThree.Body | html }}</p>
          {{ range $i, $item := .DestinationDetail.SectionThree.Items }}
            <div class="item">
              <span class="item-header">{{ $item.Header }}</span>
              {{ $item.Body }}
            </div>
          {{ end }}
        </div>
        <div class="divider"></div>
        <div class="section4">
          <div class="widgets">
            <a href="https://www.smartraveller.gov.au/destinations/asia/singapore" target="_blank"><img class="smart-traveller-link" src="https://content-room-res.s3.ap-southeast-2.amazonaws.com/attr_smartraveller.png"/></a>
          </div>
          <div class="two-columns">
            <div class="header">{{ .DestinationDetail.SectionFour.Header }}</div>
            <p>{{ .DestinationDetail.SectionFour.Body | html }}</p>
            {{ range $i, $item := .DestinationDetail.SectionFour.Items }}
            <div class="item"><span>{{ $item.Header }}</span>&nbsp;/&nbsp;<span>{{ $item.Body }}</span></div>
            {{ end }}
          </div>
        </div>
        <div class="divider"></div>
        <div class="section5">
          <div class="header">{{ .DestinationDetail.SectionFive.Header }}</div>
          <div class="body">{{ .DestinationDetail.SectionFive.Body | html }}</div>
        </div>
      </div>
      <div class="footer-section">
        <img src="{{ .DestinationDetail.FooterImage }}"/>
      </div>
    </div>
  </body>
</html>
`

func CreateClientQuoteInviteTemplate() *template.Template {
	master := CreateMasterEmailTemplate()

	template.Must(
		template.Must(
			master.New("CONTENT").Parse(ClientQuoteInviteTemplate),
		).New("SIGNATURE").Parse(EmailSignatureTemplate),
	)

	return master
	// t := template.New("MASTER")

	// return template.Must(t.Parse(ClientQuoteInviteTemplate))
}
