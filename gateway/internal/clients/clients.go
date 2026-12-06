package clients

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// ServiceError - ошибка при обращении к сервису, Status == 0 значит что до сервиса не достучались (упал, таймаут)
// Message - текст ошибки для клиента, Err - исходная причина
type ServiceError struct {
	Service string
	Status  int
	Message string
	Err     error
}

func (e *ServiceError) Error() string {
	var msg string
	if e.Status == 0 {
		msg = e.Service + " unavailable"
	} else {
		msg = fmt.Sprintf("%s returned %d: %s", e.Service, e.Status, e.Message)
	}
	if e.Err != nil {
		msg += ": " + e.Err.Error()
	}
	return msg
}

func (e *ServiceError) Unwrap() error {
	return e.Err
}

// newHTTPClient - таймаут только на ожидание ответа, а не на весь запрос
// иначе большой файл по медленной сети обрывался бы как "сервис недоступен"
func newHTTPClient() *http.Client {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.ResponseHeaderTimeout = 15 * time.Second
	return &http.Client{Transport: t}
}

func send(c *http.Client, service string, req *http.Request) (*http.Response, error) {
	resp, err := c.Do(req)
	if err != nil {
		return nil, &ServiceError{Service: service, Err: err}
	}
	if resp.StatusCode >= 400 {
		defer resp.Body.Close()
		var body struct {
			Error string `json:"error"`
		}
		json.NewDecoder(resp.Body).Decode(&body)
		return nil, &ServiceError{Service: service, Status: resp.StatusCode, Message: body.Error}
	}
	return resp, nil
}

func sendJSON(c *http.Client, service string, req *http.Request, out any) error {
	resp, err := send(c, service, req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return &ServiceError{Service: service, Status: http.StatusBadGateway, Message: "некорректный ответ сервиса", Err: err}
	}
	return nil
}
