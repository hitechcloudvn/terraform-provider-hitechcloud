// Copyright (c) HiTechCloud Vietnam. SPDX-License-Identifier: MPL-2.0

package client

import (
	"context"
	"fmt"
)

// LoginResult is the outcome of POST /login.
type LoginResult struct {
	Token        string
	RefreshToken string
}

// Login performs POST /login through the SDK (which also answers a
// second-factor challenge when configured) and stores the token pair.
func (c *Client) Login(ctx context.Context, username, password string) (*LoginResult, error) {
	sdk := c.SDK()
	if _, err := sdk.LoginContext(ctx, username, password, ""); err != nil {
		return nil, convertError(err)
	}
	result := &LoginResult{Token: sdk.Token(), RefreshToken: sdk.RefreshToken()}
	if result.Token == "" {
		return nil, fmt.Errorf("login response did not include a token")
	}
	return result, nil
}

// Logout performs POST /logout, invalidating the current token.
func (c *Client) Logout(ctx context.Context) error {
	return c.Post(ctx, "/api/logout", nil, nil)
}

// RefreshToken exchanges a refresh token for a new access token using
// POST /token and stores the new pair.
func (c *Client) RefreshToken(ctx context.Context, refreshToken string) (*LoginResult, error) {
	var raw any
	if err := c.Post(ctx, "/api/token", Query("refresh_token", refreshToken), &raw); err != nil {
		return nil, err
	}
	result := &LoginResult{
		Token:        FirstString(raw, "token", "access_token"),
		RefreshToken: FirstString(raw, "refresh", "refresh_token"),
	}
	if result.Token == "" {
		return nil, fmt.Errorf("token refresh response did not include a token")
	}
	rt := result.RefreshToken
	if rt == "" {
		rt = refreshToken
	}
	if err := c.rebuild(result.Token, rt); err != nil {
		return nil, err
	}
	return result, nil
}

// RevokeToken invalidates a refresh token via POST /revoke.
func (c *Client) RevokeToken(ctx context.Context, refreshToken string) error {
	return c.Post(ctx, "/api/revoke", Query("refresh_token", refreshToken), nil)
}

// Account mirrors the registration details returned by GET /api/details.
type Account struct {
	ID            string
	Email         string
	Type          string
	FirstName     string
	LastName      string
	CompanyName   string
	TaxID         string
	Gender        string
	NationalID    string
	Birthday      string
	PhoneNumber   string
	Country       string
	State         string
	City          string
	Address       string
	Postcode      string
	Currency      string
	BankName      string
	BankAccount   string
	BankAccountNm string
}

// GetAccount returns registration details for the authenticated account
// (GET /api/details).
func (c *Client) GetAccount(ctx context.Context) (*Account, error) {
	var raw any
	if err := c.Get(ctx, "/api/details", nil, &raw); err != nil {
		return nil, err
	}
	return parseAccount(raw), nil
}

func parseAccount(raw any) *Account {
	return &Account{
		ID:            FirstString(raw, "id", "client_id", "user_id", "account_id"),
		Email:         FirstString(raw, "email", "email_address", "mail"),
		Type:          FirstString(raw, "type", "account_type", "client_type"),
		FirstName:     FirstString(raw, "firstname", "first_name", "fname"),
		LastName:      FirstString(raw, "lastname", "last_name", "lname"),
		CompanyName:   FirstString(raw, "companyname", "company_name", "company", "organization"),
		TaxID:         FirstString(raw, "taxid", "tax_id", "vat"),
		Gender:        FirstString(raw, "gender"),
		NationalID:    FirstString(raw, "nationalid", "national_id"),
		Birthday:      FirstString(raw, "birthday", "birth_date", "dob"),
		PhoneNumber:   FirstString(raw, "phonenumber", "phone_number", "phone"),
		Country:       FirstString(raw, "country"),
		State:         FirstString(raw, "state"),
		City:          FirstString(raw, "city"),
		Address:       FirstString(raw, "address1", "address", "address_1"),
		Postcode:      FirstString(raw, "postcode", "zip", "postal_code"),
		Currency:      FirstString(raw, "currency"),
		BankName:      FirstString(raw, "bankname", "bank_name"),
		BankAccount:   FirstString(raw, "bankaccount", "bank_account"),
		BankAccountNm: FirstString(raw, "bankaccountname", "bank_account_name"),
	}
}
