package main

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
)

func handler(ctx context.Context, request events.ALBTargetGroupRequest) (events.ALBTargetGroupResponse, error) {
	// Extract the incoming request details
	method := request.HTTPMethod
	path := request.Path
	headers := request.Headers
	body := request.Body

	// Replace the base URL with the target URL
	targetURL := "https://api.staging-roomresservices.com" // Replace with your target API URL

	// Create a new URL by combining the base URL and the original path
	proxyURL, err := url.Parse(targetURL)
	if err != nil {
		return events.ALBTargetGroupResponse{}, err
	}
	proxyURL.Path = path

	// Create a new HTTP request
	req, err := http.NewRequest(method, proxyURL.String(), strings.NewReader(body))
	if err != nil {
		return events.ALBTargetGroupResponse{}, err
	}

	// Copy headers from the original request to the new request
	for key, value := range headers {
		req.Header.Set(key, value)
	}

	// Perform the HTTP request to the target URL
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return events.ALBTargetGroupResponse{}, err
	}
	defer resp.Body.Close()

	// Read the response body
	respBody := ""
	if resp.Body != nil {
		respBytes := make([]byte, 1024)
		for {
			n, err := resp.Body.Read(respBytes)
			if n == 0 || err != nil {
				break
			}
			respBody += string(respBytes[:n])
		}
	}

	// Create a response to return to the CloudFront distribution
	response := events.ALBTargetGroupResponse{
		StatusCode:        resp.StatusCode,
		StatusDescription: fmt.Sprintf("%d %s", resp.StatusCode, http.StatusText(resp.StatusCode)),
		Headers:           resp.Header,
		Body:              respBody,
	}

	return response, nil
}

func main() {
	lambda.Start(handler)
}
