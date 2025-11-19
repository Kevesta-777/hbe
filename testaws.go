package main

import (
	"fmt"

	//"github.com/aws/aws-sdk-go/aws/session"
	//"github.com/aws/aws-sdk-go/service/elasticache"
	//"github.com/aws/aws-sdk-go/service/s3"
	"github.com/bradfitz/gomemcache/memcache"
)

func main() {

	/*
		sess, err := session.NewSession()
		if err != nil {
			fmt.Println("Error creating session ", err)
			return
		}
		svc := s3.New(sess)

		fmt.Printf("test \n")
		fmt.Printf("test %v \n", svc)

		svc_cache := elasticache.New(sess)

		fmt.Printf("test %v \n", svc_cache)
	*/

	{
		//mc := memcache.New("hbe-search1.jdxe9z.0001.apse2.cache.amazonaws.com:11211")
		mc := memcache.New("localhost:11211")

		//mc := memcache.New("hbe-search.jdxe9z.0001.apse2.cache.amazonaws.com:11211")

		{
			err := mc.Set(&memcache.Item{Key: "key_one", Value: []byte("test")})
			if err != nil {
				panic(err)
			}
		}

		{
			val, err := mc.Get("key_one")
			if err != nil {
				panic(err)
			}

			fmt.Printf("---%s--- \n", val.Value)
		}
	}
}
