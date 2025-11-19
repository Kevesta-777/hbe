module roomres

go 1.20

replace gitlab.com/dmitry-room-res/hbe => ./roomres

require (
	github.com/SebastiaanKlippert/go-wkhtmltopdf v1.7.2
	github.com/agnivade/levenshtein v1.1.1
	github.com/ahmetb/go-linq v3.0.0+incompatible
	github.com/aws/aws-sdk-go v1.42.25
	github.com/bradfitz/gomemcache v0.0.0-20190913173617-a41fca850d0b
	github.com/cavaliercoder/grab v2.0.0+incompatible
	github.com/clbanning/mxj v1.8.4
	github.com/dgrijalva/jwt-go v3.2.0+incompatible
	github.com/disintegration/gift v1.2.1
	github.com/go-errors/errors v1.4.1
	github.com/jasonlvhit/gocron v0.0.1
	github.com/jinzhu/gorm v1.9.16
	github.com/joho/godotenv v1.4.0
	github.com/labstack/echo v3.3.10+incompatible
	github.com/labstack/gommon v0.3.1
	github.com/lib/pq v1.10.4
	github.com/maxmind/geoip2-csv-converter v1.3.0
	github.com/nfnt/resize v0.0.0-20180221191011-83c6a9932646
	github.com/patrickmn/go-cache v2.1.0+incompatible
	github.com/pkg/sftp v1.13.4
	github.com/rs/cors v1.8.2
	github.com/satori/go.uuid v1.2.0
	github.com/sendgrid/sendgrid-go v3.10.4+incompatible
	github.com/stripe/stripe-go/v74 v74.25.0
	github.com/tomnomnom/linkheader v0.0.0-20180905144013-02ca5825eb80
	github.com/xuri/excelize/v2 v2.7.1
	golang.org/x/crypto v0.8.0
	golang.org/x/net v0.9.0
	gopkg.in/ezzarghili/recaptcha-go.v4 v4.3.0
	gopkg.in/mgo.v2 v2.0.0-20190816093944-a6b53ec6cb22
)

require (
	github.com/jinzhu/inflection v1.0.0 // indirect
	github.com/jmespath/go-jmespath v0.4.0 // indirect
	github.com/kr/fs v0.1.0 // indirect
	github.com/kr/text v0.2.0 // indirect
	github.com/mattn/go-colorable v0.1.11 // indirect
	github.com/mattn/go-isatty v0.0.14 // indirect
	github.com/mikioh/ipaddr v0.0.0-20190404000644-d465c8ab6721 // indirect
	github.com/mohae/deepcopy v0.0.0-20170929034955-c48cc78d4826 // indirect
	github.com/pkg/errors v0.9.1 // indirect
	github.com/richardlehane/mscfb v1.0.4 // indirect
	github.com/richardlehane/msoleps v1.0.3 // indirect
	github.com/sendgrid/rest v2.6.6+incompatible // indirect
	github.com/valyala/bytebufferpool v1.0.0 // indirect
	github.com/valyala/fasttemplate v1.2.1 // indirect
	github.com/xuri/efp v0.0.0-20220603152613-6918739fd470 // indirect
	github.com/xuri/nfp v0.0.0-20220409054826-5e722a1d9e22 // indirect
	golang.org/x/sys v0.7.0 // indirect
	golang.org/x/text v0.9.0 // indirect
)

replace github.com/satori/go.uuid v1.2.0 => github.com/satori/go.uuid v1.2.1-0.20181028125025-b2ce2384e17b
