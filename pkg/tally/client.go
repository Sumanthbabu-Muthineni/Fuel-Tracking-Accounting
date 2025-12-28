package tally

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"diesel-tally-system/pkg/models"
)

type Client struct {
	baseURL    string
	httpClient *http.Client
	mockMode   bool
	voucherDir string
}

func NewClient(baseURL string) *Client {
	mockMode := os.Getenv("MOCK_MODE") == "true"
	voucherDir := os.Getenv("VOUCHER_DIR")
	if voucherDir == "" {
		voucherDir = "/tmp/vouchers"
	}

	// Create voucher directory if in mock mode
	if mockMode {
		os.MkdirAll(voucherDir, 0755)
	}

	return &Client{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		mockMode:   mockMode,
		voucherDir: voucherDir,
	}
}

func (c *Client) SendVoucher(ctx context.Context, tx *models.Transaction) (string, error) {
	// Mock mode - simulate Tally sync without actual connection
	if c.mockMode {
		xmlData, _ := c.buildVoucherXML(tx)
		return c.mockSendVoucher(tx, xmlData)
	}

	// Ensure all required ledgers exist before creating voucher
	if err := c.ensureLedgersExist(ctx, tx); err != nil {
		return "", fmt.Errorf("failed to ensure ledgers exist: %w", err)
	}

	var xmlData string
	var err error

	switch tx.TransactionType {
	case models.TransactionTypeInflow:
		xmlData, err = c.buildPurchaseVoucher(tx)
	case models.TransactionTypeOutflow:
		xmlData, err = c.buildConsumptionVoucher(tx)
	default:
		return "", fmt.Errorf("unsupported transaction type: %s", tx.TransactionType)
	}

	if err != nil {
		return "", fmt.Errorf("failed to build voucher XML: %w", err)
	}

	// DEBUG: Log the actual XML being sent to Tally
	fmt.Printf("\n=== SENDING XML TO TALLY ===\n%s\n=== END XML REQUEST ===\n\n", xmlData)

	req, err := http.NewRequestWithContext(ctx, "POST", c.baseURL, bytes.NewBufferString(xmlData))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "text/xml")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request to tally: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	// DEBUG: Log the full response from Tally
	fmt.Printf("\n=== TALLY RESPONSE ===\n")
	fmt.Printf("Status Code: %d\n", resp.StatusCode)
	fmt.Printf("Response Body:\n%s\n", string(body))
	fmt.Printf("=== END TALLY RESPONSE ===\n\n")

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("tally returned error status %d: %s", resp.StatusCode, string(body))
	}

	voucherNo, err := c.parseVoucherResponse(body)
	if err != nil {
		return "", fmt.Errorf("failed to parse response: %w", err)
	}

	return voucherNo, nil
}

func (c *Client) buildVoucherXML(tx *models.Transaction) (string, error) {
	switch tx.TransactionType {
	case models.TransactionTypeInflow:
		return c.buildPurchaseVoucher(tx)
	case models.TransactionTypeOutflow:
		return c.buildConsumptionVoucher(tx)
	default:
		return "", fmt.Errorf("unsupported transaction type: %s", tx.TransactionType)
	}
}

// mockSendVoucher simulates Tally sync for testing without Tally Prime
func (c *Client) mockSendVoucher(tx *models.Transaction, xmlData string) (string, error) {
	// Generate mock voucher number
	timestamp := time.Now().Format("20060102-150405")
	var voucherPrefix string
	if tx.TransactionType == models.TransactionTypeInflow {
		voucherPrefix = "MOCK-PUR"
	} else {
		voucherPrefix = "MOCK-STK"
	}
	voucherNo := fmt.Sprintf("%s-%s", voucherPrefix, timestamp)

	// Save XML to file for inspection
	filename := filepath.Join(c.voucherDir, fmt.Sprintf("%s.xml", voucherNo))
	if err := os.WriteFile(filename, []byte(xmlData), 0644); err != nil {
		return "", fmt.Errorf("failed to write mock voucher: %w", err)
	}

	// Simulate processing time
	time.Sleep(100 * time.Millisecond)

	return voucherNo, nil
}

func (c *Client) ensureLedgersExist(ctx context.Context, tx *models.Transaction) error {
	var ledgersToCreate []struct {
		name   string
		parent string
	}

	// Determine which ledgers are needed based on transaction type
	if tx.TransactionType == models.TransactionTypeInflow {
		// For INFLOW: need vendor ledger and Diesel Stock
		vendorName := "Unknown Vendor"
		if tx.VendorName != nil && *tx.VendorName != "" {
			vendorName = *tx.VendorName
		}
		ledgersToCreate = append(ledgersToCreate,
			struct {
				name   string
				parent string
			}{vendorName, "Sundry Creditors"},
			struct {
				name   string
				parent string
			}{"Diesel Stock", "Current Assets"},
		)
	} else {
		// For OUTFLOW: need Diesel Expense and Diesel Stock
		ledgersToCreate = append(ledgersToCreate,
			struct {
				name   string
				parent string
			}{"Diesel Expense", "Indirect Expenses"},
			struct {
				name   string
				parent string
			}{"Diesel Stock", "Current Assets"},
		)
	}

	// Create each ledger (Tally will ignore if already exists)
	for _, ledger := range ledgersToCreate {
		if err := c.createLedger(ctx, ledger.name, ledger.parent); err != nil {
			// Log but don't fail - ledger might already exist
			fmt.Printf("Note: Could not create ledger %s: %v\n", ledger.name, err)
		}
	}

	return nil
}

func (c *Client) createLedger(ctx context.Context, name, parent string) error {
	xmlData := fmt.Sprintf(`<ENVELOPE>
  <HEADER>
    <VERSION>1</VERSION>
    <TALLYREQUEST>Import</TALLYREQUEST>
    <TYPE>Data</TYPE>
    <ID>All Masters</ID>
  </HEADER>
  <BODY>
    <DESC></DESC>
    <DATA>
      <TALLYMESSAGE>
        <LEDGER NAME="%s" ACTION="Create">
          <NAME>%s</NAME>
          <PARENT>%s</PARENT>
          <ISBILLWISEON>No</ISBILLWISEON>
          <ISCOSTCENTRESON>No</ISCOSTCENTRESON>
        </LEDGER>
      </TALLYMESSAGE>
    </DATA>
  </BODY>
</ENVELOPE>`, name, name, parent)

	req, err := http.NewRequestWithContext(ctx, "POST", c.baseURL, bytes.NewBufferString(xmlData))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "text/xml")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}

	// Check if ledger was created or already exists
	responseStr := string(body)
	if bytes.Contains(body, []byte("<CREATED>1</CREATED>")) ||
		bytes.Contains(body, []byte("<ALTERED>0</ALTERED>")) ||
		bytes.Contains(body, []byte("already exists")) {
		return nil
	}

	return fmt.Errorf("unexpected response: %s", responseStr)
}

func (c *Client) Ping(ctx context.Context) error {
	xmlData := `<ENVELOPE><HEADER><VERSION>1</VERSION><TALLYREQUEST>Export</TALLYREQUEST><TYPE>Data</TYPE><ID>CompanyInfo</ID></HEADER><BODY><DESC><STATICVARIABLES><SVEXPORTFORMAT>$$SysName:XML</SVEXPORTFORMAT></STATICVARIABLES></DESC></BODY></ENVELOPE>`

	req, err := http.NewRequestWithContext(ctx, "POST", c.baseURL, bytes.NewBufferString(xmlData))
	if err != nil {
		return fmt.Errorf("failed to create ping request: %w", err)
	}

	req.Header.Set("Content-Type", "text/xml")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to ping tally: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("tally ping failed with status: %d", resp.StatusCode)
	}

	return nil
}
