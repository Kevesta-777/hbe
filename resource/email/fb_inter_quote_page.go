package resource

import "html/template"

const FbInterQuotePageTemplate string = `
<!DOCTYPE html>
<html>
<head>
  <meta property="og:url" content="{{ .PageUrl }}"/> 
  <meta property="og:title" content="{{ .Title }}"/>
  <meta property="og:description" content="{{ .Description }}"/>
  <meta property="og:site_name" content="Room-Res.com - Wholesale Hotel Bookings for Travel Agents"/>
  <meta property="og:type" content="website"/>
  <meta property="og:image" content="{{ .ImageUrl }}"/>
  <meta property="fb:app_id" content="{{ .FbAppId }}"/>
</head>
<body>
    <!-- Optional: You can include a message or additional content on this page -->
    <p>Loading ...</p>

    <!-- JavaScript to perform the redirect -->
    <script>
        window.location.href = "{{ .PageUrl }}";
    </script>
</body>
</html>
`

func CreateFbInterQuotePageTemplate() *template.Template {

	t := template.New("MASTER")

	return template.Must(t.Parse(FbInterQuotePageTemplate))
}
