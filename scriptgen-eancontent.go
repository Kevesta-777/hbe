package main

import (
  "fmt"
  "text/template"
  "os"
)

type Value struct {
  TableName string
}


func main() {

  values := []string{
    "attributelist",
    "roomtypelist",
    "propertytypelist",
    "chainlist",
    "propertydescriptionlist",
    "propertyfeeslist",
    "propertymandatoryfeeslist",
    "recreationdescriptionlist",
    "propertyamenitieslist",
    "propertybusinessamenitieslist",
    "propertylocationlist",
    "propertynationalratingslist",
    "propertyrenovationslist",
    "propertyroomslist",
    "areaattractionslist",
    "diningdescriptionlist",
    "spadescriptionlist",
    "whattoexpectlist",
    "propertyattributelink",
    "hotelimagelist",
    "activepropertylist",
  }

  tempStr := `
  ALTER TABLE {{.TableName}} RENAME TO {{.TableName}}_tmp_20180324;
  ALTER TABLE {{.TableName}}_tmp RENAME TO {{.TableName}};
  `

  t := template.Must(template.New("template").Parse(tempStr))

  for _, value := range values {

    v := &Value{  TableName : value}

    fmt.Print("\n")

    t.Execute(os.Stdout, v)
  }

}
