// Copyright (c) HiTechCloud Vietnam. SPDX-License-Identifier: MPL-2.0

package client

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"strings"
)

// ---------------------------------------------------------------------------
// Orders (POST /order/{product_id}, POST /domain/order, POST /certificate/order)
// and the invoice payment that activates them. Modelled on the reseller
// modules (hitechcloud-reseller-php Provisioner / InvoicePayer).
// ---------------------------------------------------------------------------

// OrderResult is the decoded answer of an order endpoint.
type OrderResult struct {
	OrderNumber string
	InvoiceID   string
	Items       []map[string]any
	Raw         map[string]any
}

// FirstItemID returns the id of the first created item (service, domain or
// certificate id) or "".
func (o *OrderResult) FirstItemID() string {
	for _, it := range o.Items {
		if id := FirstString(it, "id", "service_id", "domain_id", "account_id"); id != "" && id != "0" {
			return id
		}
	}
	for _, key := range []string{"service_id", "domain_id", "certificate_id", "account_id", "id"} {
		if id := FirstString(o.Raw, key); id != "" && id != "0" {
			return id
		}
	}
	return ""
}

func parseOrderResult(raw map[string]any) *OrderResult {
	res := &OrderResult{Raw: raw}
	res.OrderNumber = FirstString(raw, "order_num", "order_number", "order_id")
	inv := FirstString(raw, "invoice_id", "invoice")
	if inv != "0" {
		res.InvoiceID = inv
	}
	for _, it := range ExtractList(First(raw, "items")) {
		if m, ok := AsMap(it); ok {
			res.Items = append(res.Items, m)
		}
	}
	return res
}

func (c *Client) postOrder(ctx context.Context, path string, body map[string]any) (*OrderResult, error) {
	var raw any
	if err := c.DoJSON(ctx, http.MethodPost, path, body, &raw); err != nil {
		return nil, err
	}
	m, _ := AsMap(raw)
	if m == nil {
		m = map[string]any{}
	}
	return parseOrderResult(m), nil
}

// OrderProduct orders a new service (POST /order/{product_id}). body may carry
// cycle, domain, custom (object), promocode, pay_method and aff_id.
func (c *Client) OrderProduct(ctx context.Context, productID string, body map[string]any) (*OrderResult, error) {
	return c.postOrder(ctx, "/api/order/"+PathEscape(productID), body)
}

// OrderDomainJSON orders a domain registration or transfer (POST /domain/order).
func (c *Client) OrderDomainJSON(ctx context.Context, body map[string]any) (*OrderResult, error) {
	return c.postOrder(ctx, "/api/domain/order", body)
}

// OrderCertificateJSON orders an SSL certificate (POST /certificate/order).
func (c *Client) OrderCertificateJSON(ctx context.Context, body map[string]any) (*OrderResult, error) {
	return c.postOrder(ctx, "/api/certificate/order", body)
}

// PayInvoiceWithCredit pays an invoice from the account balance
// (POST /invoice/{id}/credit without amount = pay in full).
func (c *Client) PayInvoiceWithCredit(ctx context.Context, invoiceID string) error {
	return c.Post(ctx, "/api/invoice/"+PathEscape(invoiceID)+"/credit", nil, nil)
}

// GetInvoiceRaw returns invoice details (GET /invoice/{id}) as a map.
func (c *Client) GetInvoiceRaw(ctx context.Context, invoiceID string) (map[string]any, error) {
	m, err := c.getMap(ctx, "/api/invoice/"+PathEscape(invoiceID), nil)
	if err != nil {
		return nil, err
	}
	if inner, ok := AsMap(First(m, "invoice")); ok {
		return inner, nil
	}
	return m, nil
}

// GetServiceRaw returns the service details object (GET /service/{id}).
func (c *Client) GetServiceRaw(ctx context.Context, id string) (map[string]any, error) {
	m, err := c.getMap(ctx, "/api/service/"+PathEscape(id), nil)
	if err != nil {
		return nil, err
	}
	if inner, ok := AsMap(First(m, "service", "account")); ok {
		return inner, nil
	}
	return m, nil
}

// ServiceRoutes returns the routes a service supports (GET /service/{id}/methods)
// as a set of "METHOD /route" strings, e.g. "POST /service/@id/htcpve/power".
func (c *Client) ServiceRoutes(ctx context.Context, id string) (map[string]bool, error) {
	list, err := c.getList(ctx, "/api/service/"+PathEscape(id)+"/methods", nil)
	if err != nil {
		return nil, err
	}
	out := map[string]bool{}
	for _, it := range list {
		m, ok := AsMap(it)
		if !ok {
			continue
		}
		method := strings.ToUpper(FirstString(m, "method", "type"))
		route := FirstString(m, "route", "path", "url")
		if route == "" {
			continue
		}
		if !strings.HasPrefix(route, "/") {
			route = "/" + route
		}
		route = strings.TrimPrefix(route, "/api")
		out[method+" "+route] = true
	}
	return out, nil
}

// SortedRoutes returns the keys of a route set in a stable order.
func SortedRoutes(routes map[string]bool) []string {
	out := make([]string, 0, len(routes))
	for r := range routes {
		out = append(out, r)
	}
	sort.Strings(out)
	return out
}

// ---------------------------------------------------------------------------
// Power control. Each provisioning module exposes power through a different
// route; the module in use is detected from GET /service/{id}/methods.
// ---------------------------------------------------------------------------

// Power drivers.
const (
	PowerDriverPVE       = "htcpve"
	PowerDriverBasic     = "basic" // /poweron, /poweroff, /status (dedicated, EasyDCIM, ...)
	PowerDriverVZ        = "htcvz"
	PowerDriverFibaCloud = "fibacloud"
	PowerDriverVMs       = "vms"
)

// Normalised power states.
const (
	PowerRunning = "running"
	PowerStopped = "stopped"
)

// DetectPowerDriver picks the power driver for a set of service routes, or "".
func DetectPowerDriver(routes map[string]bool) string {
	switch {
	case routes["POST /service/@id/htcpve/power"]:
		return PowerDriverPVE
	case routes["POST /service/@id/poweron"] && routes["POST /service/@id/poweroff"]:
		return PowerDriverBasic
	case routes["POST /service/@id/htcvz/power"]:
		return PowerDriverVZ
	case routes["POST /service/@id/fibacloud/power"]:
		return PowerDriverFibaCloud
	case routes["POST /service/@id/vms/@vmid/start"] && routes["POST /service/@id/vms/@vmid/stop"]:
		return PowerDriverVMs
	}
	return ""
}

// NormalizePowerState maps the many power words used by the modules to
// "running" / "stopped" ("" when unknown).
func NormalizePowerState(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "running", "on", "online", "started", "start", "active", "up", "poweredon", "powered_on", "1", "true":
		return PowerRunning
	case "stopped", "off", "offline", "shutdown", "shutoff", "stop", "down", "poweredoff", "powered_off", "halted", "0", "false":
		return PowerStopped
	}
	return ""
}

func powerFrom(raw any) string {
	for _, key := range []string{"status.power", "power", "status.status", "status.state", "state", "power_status", "status", "vm.status"} {
		if s := NormalizePowerState(FirstString(raw, key)); s != "" {
			return s
		}
	}
	return ""
}

// GetPowerState returns the normalised power state of a service.
func (c *Client) GetPowerState(ctx context.Context, id, driver string) (string, error) {
	base := "/api/service/" + PathEscape(id)
	var path string
	switch driver {
	case PowerDriverPVE:
		path = base + "/htcpve/status"
	case PowerDriverBasic:
		path = base + "/status"
	case PowerDriverVZ:
		path = base + "/htcvz/status"
	case PowerDriverFibaCloud:
		path = base + "/fibacloud/status"
	case PowerDriverVMs:
		vms, err := c.getList(ctx, base+"/vms", nil)
		if err != nil {
			return "", err
		}
		state := ""
		for _, vm := range vms {
			s := powerFrom(vm)
			if s == PowerRunning {
				return PowerRunning, nil
			}
			if s != "" {
				state = s
			}
		}
		return state, nil
	default:
		return "", fmt.Errorf("service %s exposes no power control in the User API", id)
	}
	var raw any
	if err := c.Get(ctx, path, nil, &raw); err != nil {
		return "", err
	}
	return powerFrom(raw), nil
}

// SetPowerState switches a service on ("running") or off ("stopped").
func (c *Client) SetPowerState(ctx context.Context, id, driver, state string) error {
	on := state == PowerRunning
	base := "/api/service/" + PathEscape(id)
	switch driver {
	case PowerDriverPVE:
		return c.Post(ctx, base+"/htcpve/power", Query("action", pick(on, "start", "stop")), nil)
	case PowerDriverBasic:
		return c.Post(ctx, base+pick(on, "/poweron", "/poweroff"), nil, nil)
	case PowerDriverVZ:
		return c.Post(ctx, base+"/htcvz/power", Query("action", pick(on, "on", "off")), nil)
	case PowerDriverFibaCloud:
		return c.Post(ctx, base+"/fibacloud/power", Query("action", pick(on, "on", "off")), nil)
	case PowerDriverVMs:
		vms, err := c.getList(ctx, base+"/vms", nil)
		if err != nil {
			return err
		}
		if len(vms) == 0 {
			return fmt.Errorf("service %s has no virtual machines to %s", id, pick(on, "start", "stop"))
		}
		for _, vm := range vms {
			vmid := FirstString(vm, "id", "vmid", "vm_id")
			if vmid == "" {
				continue
			}
			if err := c.Post(ctx, base+"/vms/"+PathEscape(vmid)+pick(on, "/start", "/stop"), nil, nil); err != nil {
				return err
			}
		}
		return nil
	}
	return fmt.Errorf("service %s exposes no power control in the User API", id)
}

func pick(cond bool, a, b string) string {
	if cond {
		return a
	}
	return b
}

// ---------------------------------------------------------------------------
// ClouDNS zones bound to a service (/service/{id}/cloudns/...).
// ---------------------------------------------------------------------------

// CloudnsRecord is one record of a ClouDNS zone.
type CloudnsRecord struct {
	ID       string
	Type     string
	Name     string
	Content  string
	TTL      string
	Priority string
}

func parseCloudnsRecord(key string, m map[string]any) CloudnsRecord {
	r := CloudnsRecord{
		ID:       FirstString(m, "id", "record_id"),
		Type:     strings.ToUpper(FirstString(m, "type", "record_type")),
		Name:     FirstString(m, "name", "host"),
		Content:  FirstString(m, "content", "record", "value", "address"),
		TTL:      FirstString(m, "ttl"),
		Priority: FirstString(m, "priority", "prio"),
	}
	if r.ID == "" {
		r.ID = key
	}
	return r
}

// ListCloudnsZones lists the DNS zones of a service.
func (c *Client) ListCloudnsZones(ctx context.Context, serviceID string) ([]any, error) {
	return c.getList(ctx, "/api/service/"+PathEscape(serviceID)+"/cloudns/zones", nil)
}

// ListCloudnsRecords lists the records of a zone.
func (c *Client) ListCloudnsRecords(ctx context.Context, serviceID, domain string) ([]CloudnsRecord, error) {
	var raw any
	path := "/api/service/" + PathEscape(serviceID) + "/cloudns/zone/" + PathEscape(domain) + "/records"
	if err := c.Get(ctx, path, nil, &raw); err != nil {
		return nil, err
	}
	var out []CloudnsRecord
	if m, ok := AsMap(raw); ok {
		if inner, ok := AsMap(First(m, "records")); ok {
			m = inner
		}
		if First(m, "records") == nil {
			// Keyed object: {"<id>": {...}}.
			keys := make([]string, 0, len(m))
			for k := range m {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				if rec, ok := AsMap(m[k]); ok {
					out = append(out, parseCloudnsRecord(k, rec))
				}
			}
			if len(out) > 0 {
				return out, nil
			}
		}
	}
	for _, it := range ExtractList(raw, "records") {
		if m, ok := AsMap(it); ok {
			out = append(out, parseCloudnsRecord("", m))
		}
	}
	return out, nil
}

// CreateCloudnsRecord adds a record and returns its id ("" when the API does
// not return one; callers then look the record up).
func (c *Client) CreateCloudnsRecord(ctx context.Context, serviceID, domain string, rec CloudnsRecord) (string, error) {
	path := "/api/service/" + PathEscape(serviceID) + "/cloudns/zone/" + PathEscape(domain) + "/record"
	m, err := c.postMap(ctx, path, Query("type", rec.Type, "name", rec.Name, "content", rec.Content, "ttl", rec.TTL, "priority", rec.Priority))
	if err != nil {
		return "", err
	}
	return FirstString(m, "id", "record_id", "data.id"), nil
}

// UpdateCloudnsRecord modifies a record.
func (c *Client) UpdateCloudnsRecord(ctx context.Context, serviceID, domain string, rec CloudnsRecord) error {
	path := "/api/service/" + PathEscape(serviceID) + "/cloudns/zone/" + PathEscape(domain) + "/record/" + PathEscape(rec.ID)
	return c.Put(ctx, path, Query("type", rec.Type, "name", rec.Name, "content", rec.Content, "ttl", rec.TTL, "priority", rec.Priority), nil)
}

// DeleteCloudnsRecord removes a record.
func (c *Client) DeleteCloudnsRecord(ctx context.Context, serviceID, domain, recordID string) error {
	path := "/api/service/" + PathEscape(serviceID) + "/cloudns/zone/" + PathEscape(domain) + "/record/" + PathEscape(recordID)
	return c.Delete(ctx, path, nil, nil)
}

// ---------------------------------------------------------------------------
// Licences.
// ---------------------------------------------------------------------------

// GetLicenseDetails returns the licence record of a service from whichever
// licence module the service uses (licensing or openproviderlicenses).
func (c *Client) GetLicenseDetails(ctx context.Context, serviceID string, routes map[string]bool) (map[string]any, error) {
	base := "/api/service/" + PathEscape(serviceID)
	switch {
	case routes["GET /service/@id/licensing/details"]:
		return c.getMap(ctx, base+"/licensing/details", nil)
	case routes["GET /service/@id/openproviderlicenses/details"]:
		return c.getMap(ctx, base+"/openproviderlicenses/details", nil)
	}
	return nil, fmt.Errorf("service %s exposes no licence details in the User API", serviceID)
}

// GetLicenseKey returns the licence key when the module exposes one.
func (c *Client) GetLicenseKey(ctx context.Context, serviceID string, routes map[string]bool) (string, error) {
	base := "/api/service/" + PathEscape(serviceID)
	if routes["GET /service/@id/openproviderlicenses/key"] {
		m, err := c.getMap(ctx, base+"/openproviderlicenses/key", nil)
		if err != nil {
			return "", err
		}
		return FirstString(m, "key", "license_key", "licence_key", "license"), nil
	}
	if routes["GET /service/@id/licensing/details"] {
		m, err := c.getMap(ctx, base+"/licensing/details", nil)
		if err != nil {
			return "", err
		}
		return FirstString(m, "license_key", "key", "licence_key", "license.key"), nil
	}
	return "", nil
}
