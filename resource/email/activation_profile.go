package resource

import "html/template"

const AUProfileActivationTemplate string = `
<!doctype html>
<html class="no-js" lang="en">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <title>@yield('title')</title>
    <style type="text/css">
    html, body { color:#333; font-size:14px; font-family:Helvetica, Arial, sans-serif; margin:0; }
    body { max-width:600px; padding:10px 20px; }
    </style>
  </head>
  <body>
    <p>Hi {{ .AgentName }},</p>

	<p>Great news - your account at Room-Res.com has been set up, and you are now able to log-in and start making bookings.</p>

  <p>Once you start searching destinations and hotels, you will be able to compare Net and Commissionable Online rates to find the most profitable option for you as an agent, every time. There are a number of other great benefits from using Room-Res.com, such as our no Credit Card Fees policy, and being able to easily compare rates that are non-refundable versus those with flexible cancellation and rates with or without breakfast.</p>
  <p>Across the coming weeks we’ll send a couple more emails highlighting other aspects of the site to help you get even more out of it. But as we have focused on make the site really easy to use, we are confident you’ll immediately be able to start booking great hotel deals and maximising your profit.</p>
  <p>We aren’t ones to try to hide behind small print, so want to flag that you can read the Terms of Use that are the condition of booking on our site at this link - <a href="https://room-res.com/terms-of-use" target="_blank">https://room-res.com/terms-of-use</a>.</p>
  <p>Since we launched in 2016, we have been blown away by the number of travel agents that have signed up and started using Room-Res.com. We are really excited to welcome you onboard.</p>

    <p>Kind Regards,<br />
    The&nbsp;<a href="https://room-res.com" target="_blank">Room-Res.com</a>&nbsp;team
    </p>
  </body>
</html>
`

const USProfileActivationTemplate string = `
<!doctype html>
<html class="no-js" lang="en">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <title>@yield('title')</title>
    <style type="text/css">
    html, body { color:#333; font-size:14px; font-family:Helvetica, Arial, sans-serif; margin:0; }
    body { max-width:600px; padding:10px 20px; }
    </style>
  </head>
  <body>
    <p>Dear {{ .AgentName }},</p>

    <p>Congratulations!  Your Room-Res.com account has been approved.  You are now able to log-in into your Room-Res.com account and start making hotel bookings.</p>
    <p>Room-Res.com  is a B2B hotel platform which was created for you, our travel agent partner, that will provide you with the opportunity to make hotel bookings that compare the best available net and commissionable rates.  Thus, you will not have to sacrifice profitability in favor of lower cost deals for your customers.</p>
    <p>In addition, Room-Res.com offers many other great features such as our no credit card fee policy, the ability to compare non-refundable versus flexible cancellation rates, TripAdvisor® ratings and much, much more.  To learn more about the many features that Room-Res.com offers, we recommend you attend one of our upcoming “Get to Know Room-Res.com” webinars.  To register for an upcoming webinar please contact us at us.support@room-res.com or call us at 888.788.9644.</p>
    <p>As we are driven to providing excellent customer service we will also be reaching out to you over the next few weeks to answer questions you may have regarding Room-Res.com.  However, in the interim if you need assistance in making a Room-Res.com booking or with a completed booking please don’t hesitate to contact us via email at us.support@room-res.com or call us at 888.788.9644.</p>
    <p>Once again welcome to Room-Res.com!</p>

    <p>Kind Regards,<br />
    The&nbsp;<a href="https://room-res.com" target="_blank">Room-Res.com</a>&nbsp;team
    </p>
  </body>
</html>
`
const NZProfileActivationTemplate string = `
<!doctype html>
<html class="no-js" lang="en">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <title>@yield('title')</title>
    <style type="text/css">
    html, body { color:#333; font-size:14px; font-family:Helvetica, Arial, sans-serif; margin:0; }
    body { max-width:600px; padding:10px 20px; }
    </style>
  </head>
  <body>
    <p>Dear {{ .AgentName }},</p>

    <p>Congratulations!  Your Room-Res.com account has been approved.  You are now able to log-in into your Room-Res.com account and start making hotel bookings.</p>
    <p>Room-Res.com  is a B2B hotel platform which was created for you, our travel agent partner, that will provide you with the opportunity to make hotel bookings that compare the best available net and commissionable rates.  Thus, you will not have to sacrifice profitability in favor of lower cost deals for your customers.</p>
    <p>In addition, Room-Res.com offers many other great features such as our no credit card fee policy, the ability to compare non-refundable versus flexible cancellation rates, TripAdvisor® ratings and much, much more.  To learn more about the many features that Room-Res.com offers, we recommend you attend one of our upcoming “Get to Know Room-Res.com” webinars.  To register for an upcoming webinar please contact us at nz.support@room-res.com or call us at 888.788.9644.</p>
    <p>As we are driven to providing excellent customer service we will also be reaching out to you over the next few weeks to answer questions you may have regarding Room-Res.com.  However, in the interim if you need assistance in making a Room-Res.com booking or with a completed booking please don’t hesitate to contact us via email at nz.support@room-res.com or call us at 888.788.9644.</p>
    <p>Once again welcome to Room-Res.com!</p>

    <p>Kind Regards,<br />
    The&nbsp;<a href="http://room-res.com" target="_blank">Room-Res.com</a>&nbsp;team
    </p>
  </body>
</html>
`
const INProfileActivationTemplate string = `
<!doctype html>
<html class="no-js" lang="en">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <title>@yield('title')</title>
    <style type="text/css">
    html, body { color:#333; font-size:14px; font-family:Helvetica, Arial, sans-serif; margin:0; }
    body { max-width:600px; padding:10px 20px; }
    </style>
  </head>
  <body>
    <p>Dear {{ .AgentName }},</p>

    <p>Congratulations!  Your Room-Res.com account has been approved.  You are now able to log-in into your Room-Res.com account and start making hotel bookings.</p>
    <p>Room-Res.com  is a B2B hotel platform which was created for you, our travel agent partner, that will provide you with the opportunity to make hotel bookings that compare the best available net and commissionable rates.  Thus, you will not have to sacrifice profitability in favor of lower cost deals for your customers.</p>
    <p>In addition, Room-Res.com offers many other great features such as our no credit card fee policy, the ability to compare non-refundable versus flexible cancellation rates, TripAdvisor® ratings and much, much more.  To learn more about the many features that Room-Res.com offers, we recommend you attend one of our upcoming “Get to Know Room-Res.com” webinars.  To register for an upcoming webinar please contact us at nz.support@room-res.com or call us at 888.788.9644.</p>
    <p>As we are driven to providing excellent customer service we will also be reaching out to you over the next few weeks to answer questions you may have regarding Room-Res.com.  However, in the interim if you need assistance in making a Room-Res.com booking or with a completed booking please don’t hesitate to contact us via email at in.support@room-res.com or call us at 91 8294.788.9690.</p>
    <p>Once again welcome to Room-Res.com!</p>

    <p>Kind Regards,<br />
    The&nbsp;<a href="http://room-res.com" target="_blank">Room-Res.com</a>&nbsp;team
    </p>
  </body>
</html>
`

//MARKET SPECIFIC LOGIC
func CreateAUProfileActivationTemplate() *template.Template {

	t := template.New("MASTER")

	return template.Must(t.Parse(AUProfileActivationTemplate))
}

func CreateUSProfileActivationTemplate() *template.Template {

	t := template.New("MASTER")

	return template.Must(t.Parse(USProfileActivationTemplate))
}

func CreateNZProfileActivationTemplate() *template.Template {

	t := template.New("MASTER")

	return template.Must(t.Parse(NZProfileActivationTemplate))
}
func CreateINProfileActivationTemplate() *template.Template {

	t := template.New("MASTER")

	return template.Must(t.Parse(INProfileActivationTemplate))
}
