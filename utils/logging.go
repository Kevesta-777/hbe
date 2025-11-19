package utils

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	uuid "github.com/satori/go.uuid"
)

const (
	EventTypeNone    EventType = 0
	EventTypeError   EventType = 1
	EventTypeWarning EventType = 2
	EventTypeInfo1   EventType = 3
	EventTypeInfo2   EventType = 4
	EventTypeInfo3   EventType = 5
)

type EventType int

func CreateRootLogScopeUsingDefaults() ILog {
	return NewLog(
		LogSettings{
			AllowErrors:               true,
			AllowWarnings:             true,
			MaxAllowedInfo:            GetMaxAllowedLogInfo(),
			KeepOriginalMessageFormat: GetKeepOriginalMessageFormat(),
		},
		[]ILogProvider{NewConsoleLogProvider(&LogProviderSettings{KeepOriginalMessageFormat: GetKeepOriginalMessageFormat()})}).StartLogScope(LogScopeRef{})
}

func GetKeepOriginalMessageFormat() bool {

	if a := os.Getenv("LOG_KEEP_ORIGINAL_MESSAGE_FORMAT"); a != "" {

		keepOriginalMessageFormat, err := strconv.Atoi(a)

		if err == nil {
			return keepOriginalMessageFormat == 1
		}
	}

	return false
}

func GetMaxAllowedLogInfo() EventType {

	var eventType EventType = EventTypeInfo1

	logInfoLevel, _ := strconv.Atoi(os.Getenv("LOG_INFO_LEVEL"))

	if logInfoLevel == 1 {
		eventType = EventTypeInfo1
	} else if logInfoLevel == 2 {
		eventType = EventTypeInfo2
	} else if logInfoLevel == 3 {
		eventType = EventTypeInfo3
	}

	return eventType
}

type ILogProvider interface {
	LogError(scopeRef string, source string, message string)
	LogWarning(scopeRef string, source string, message string)
	LogInformation(scopeRef string, source string, message string)
}

type ILog interface {
	AllowLogging(eventType EventType) bool
	LogEvent(eventType EventType, source string, message string)
	StartLogScope(scopeRef LogScopeRef) *LogScope
}

type LogScopeRef struct {
	Ref string
}

type LogSettings struct {
	AllowErrors    bool
	AllowWarnings  bool
	MaxAllowedInfo EventType

	KeepOriginalMessageFormat bool
}

type LogProviderSettings struct {
	KeepOriginalMessageFormat bool
}

type Log struct {
	LogSettings LogSettings
	Providers   []ILogProvider
}

func NewLog(logSettings LogSettings, providers []ILogProvider) ILog {
	return ILog(&Log{Providers: providers, LogSettings: logSettings})
}

func (m *Log) AllowLogging(eventType EventType) bool {

	if eventType == EventTypeError {
		return m.LogSettings.AllowErrors
	} else if eventType == EventTypeWarning {
		return m.LogSettings.AllowWarnings
	} else if eventType <= m.LogSettings.MaxAllowedInfo {
		return true
	}

	return false
}

func (m *Log) LogEvent(eventType EventType, source string, message string) {

	m.LogEventByRef("", eventType, source, message)
}

func (m *Log) LogEventByRef(scopeRef string, eventType EventType, source string, message string) {

	if !m.AllowLogging(eventType) {
		return
	}

	for _, provider := range m.Providers {

		if eventType == EventTypeError {
			provider.LogError(scopeRef, source, message)
		} else if eventType == EventTypeWarning {
			provider.LogWarning(scopeRef, source, message)
		} else if eventType == EventTypeInfo1 || eventType == EventTypeInfo2 || eventType == EventTypeInfo3 {
			provider.LogInformation(scopeRef, source, message)
		}
	}
}

func (m *Log) StartLogScope(scopeRef LogScopeRef) *LogScope {

	logScope := &LogScope{Log: m, Ref: scopeRef.Ref}

	if logScope.Ref == "" {

		logScope.Ref = fmt.Sprintf("%s", uuid.Must(uuid.NewV4()))
	}

	return logScope
}

type LogScope struct {
	Ref string
	Log *Log
}

func (m *LogScope) AllowLogging(eventType EventType) bool {
	return m.Log.AllowLogging(eventType)
}

func (m *LogScope) LogEvent(eventType EventType, source string, message string) {
	m.Log.LogEventByRef(m.Ref, eventType, source, message)
}

func (m *LogScope) StartLogScope(scopeRef LogScopeRef) *LogScope {

	return m.Log.StartLogScope(LogScopeRef{Ref: fmt.Sprintf("%[1]s:%[2]s", m.Ref, uuid.Must(uuid.NewV4()))})
}

var consoleLogProviderMutex = &sync.Mutex{}

type ConsoleLogProvider struct {
	Settings *LogProviderSettings
}

func NewConsoleLogProvider(settings *LogProviderSettings) ILogProvider {
	return ILogProvider(&ConsoleLogProvider{Settings: settings})
}

func (m *ConsoleLogProvider) LogMessage(message string) {

	if !m.Settings.KeepOriginalMessageFormat {
		message = strings.Replace(message, "\r\n", "###", -1)
		message = strings.Replace(message, "\n", "###", -1)
	}

	consoleLogProviderMutex.Lock()
	fmt.Printf("%s\n", message)
	consoleLogProviderMutex.Unlock()
}

func (m *ConsoleLogProvider) LogError(scopeRef string, source string, message string) {

	m.LogMessage(fmt.Sprintf("%s ERROR (%s): %s message: %s\n", time.Now().Format(time.RFC3339), scopeRef, source, message))
}

func (m *ConsoleLogProvider) LogWarning(scopeRef string, source string, message string) {

	m.LogMessage(fmt.Sprintf("%s WARNING (%s): %s message: %s\n", time.Now().Format(time.RFC3339), scopeRef, source, message))
}

func (m *ConsoleLogProvider) LogInformation(scopeRef string, source string, message string) {

	m.LogMessage(fmt.Sprintf("%s INFORMATION (%s): %s message: %s\n", time.Now().Format(time.RFC3339), scopeRef, source, message))
}
