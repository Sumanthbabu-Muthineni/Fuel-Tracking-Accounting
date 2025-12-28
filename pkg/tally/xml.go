package tally

import (
	"fmt"
	"strings"
	"time"

	"diesel-tally-system/pkg/models"
)

func (c *Client) buildPurchaseVoucher(tx *models.Transaction) (string, error) {
	// Sanity Check: If date is missing/zero from DB, use Today to prevent Tally error
	if tx.DateTime.IsZero() {
		tx.DateTime = time.Now()
	}
	// YYYYMMDD format for Tally (no dashes)
	date := tx.DateTime.Format("20060102")

	narration := fmt.Sprintf("Diesel Purchase - Zoho: %s", tx.ZohoRecordID)

	vendorName := "Unknown Vendor"
	if tx.VendorName != nil && *tx.VendorName != "" {
		vendorName = *tx.VendorName
	}

	voucherNumber := fmt.Sprintf("DSL-%s", tx.ZohoRecordID)
	amount := tx.QuantityLiters * 100 // Assuming Rs 100 per liter

	xml := fmt.Sprintf(`<ENVELOPE>
  <HEADER>
    <VERSION>1</VERSION>
    <TALLYREQUEST>Import</TALLYREQUEST>
    <TYPE>Data</TYPE>
    <ID>Vouchers</ID>
  </HEADER>
  <BODY>
    <DESC>
      <STATICVARIABLES>
        <SVCURRENTCOMPANY>Sumanth</SVCURRENTCOMPANY>
      </STATICVARIABLES>
    </DESC>
    <DATA>
      <TALLYMESSAGE>
        <VOUCHER DATE="%s" VCHTYPE="Journal" ACTION="Create">
          <DATE>%s</DATE>
          <NARRATION>%s</NARRATION>
          <VOUCHERTYPENAME>Journal</VOUCHERTYPENAME>
          <VOUCHERNUMBER>%s</VOUCHERNUMBER>
          <ALLLEDGERENTRIES.LIST>
            <LEDGERNAME>%s</LEDGERNAME>
            <ISDEEMEDPOSITIVE>No</ISDEEMEDPOSITIVE>
            <AMOUNT>%.2f</AMOUNT>
          </ALLLEDGERENTRIES.LIST>
          <ALLLEDGERENTRIES.LIST>
            <LEDGERNAME>Diesel Stock</LEDGERNAME>
            <ISDEEMEDPOSITIVE>Yes</ISDEEMEDPOSITIVE>
            <AMOUNT>-%.2f</AMOUNT>
          </ALLLEDGERENTRIES.LIST>
        </VOUCHER>
      </TALLYMESSAGE>
    </DATA>
  </BODY>
</ENVELOPE>`,
		date, date, // DATE attribute and child element
		narration, voucherNumber,
		vendorName, amount, amount,
	)

	return xml, nil
}

func (c *Client) buildConsumptionVoucher(tx *models.Transaction) (string, error) {
	// Sanity Check: If date is missing/zero from DB, use Today to prevent Tally error
	if tx.DateTime.IsZero() {
		tx.DateTime = time.Now()
	}
	// YYYYMMDD format for Tally (no dashes)
	date := tx.DateTime.Format("20060102")

	projectSite := "Site Consumption"
	if tx.ProjectSite != nil && *tx.ProjectSite != "" {
		projectSite = *tx.ProjectSite
	}

	narration := fmt.Sprintf("Diesel Consumption - %s - Zoho: %s", projectSite, tx.ZohoRecordID)
	voucherNumber := fmt.Sprintf("DSL-OUT-%s", tx.ZohoRecordID)
	amount := tx.QuantityLiters * 100 // Assuming Rs 100 per liter

	xml := fmt.Sprintf(`<ENVELOPE>
  <HEADER>
    <VERSION>1</VERSION>
    <TALLYREQUEST>Import</TALLYREQUEST>
    <TYPE>Data</TYPE>
    <ID>Vouchers</ID>
  </HEADER>
  <BODY>
    <DESC>
      <STATICVARIABLES>
        <SVCURRENTCOMPANY>Sumanth</SVCURRENTCOMPANY>
      </STATICVARIABLES>
    </DESC>
    <DATA>
      <TALLYMESSAGE>
        <VOUCHER DATE="%s" VCHTYPE="Journal" ACTION="Create">
          <DATE>%s</DATE>
          <NARRATION>%s</NARRATION>
          <VOUCHERTYPENAME>Journal</VOUCHERTYPENAME>
          <VOUCHERNUMBER>%s</VOUCHERNUMBER>
          <ALLLEDGERENTRIES.LIST>
            <LEDGERNAME>Diesel Expense</LEDGERNAME>
            <ISDEEMEDPOSITIVE>Yes</ISDEEMEDPOSITIVE>
            <AMOUNT>-%.2f</AMOUNT>
          </ALLLEDGERENTRIES.LIST>
          <ALLLEDGERENTRIES.LIST>
            <LEDGERNAME>Diesel Stock</LEDGERNAME>
            <ISDEEMEDPOSITIVE>No</ISDEEMEDPOSITIVE>
            <AMOUNT>%.2f</AMOUNT>
          </ALLLEDGERENTRIES.LIST>
        </VOUCHER>
      </TALLYMESSAGE>
    </DATA>
  </BODY>
</ENVELOPE>`,
		date, date, // DATE attribute and child element
		narration, voucherNumber, amount, amount,
	)

	return xml, nil
}

func (c *Client) parseVoucherResponse(body []byte) (string, error) {
	responseStr := string(body)

	if strings.Contains(responseStr, "<CREATED>1</CREATED>") ||
		strings.Contains(responseStr, "<ALTERED>1</ALTERED>") {
		return extractVoucherNumber(responseStr), nil
	}

	if strings.Contains(responseStr, "<ERRORS>") ||
		strings.Contains(responseStr, "Error") {
		return "", fmt.Errorf("tally rejected voucher: %s", responseStr)
	}

	return "", fmt.Errorf("unexpected tally response: %s", responseStr)
}

func extractVoucherNumber(response string) string {
	start := strings.Index(response, "<VOUCHERNUMBER>")
	if start == -1 {
		return fmt.Sprintf("VOUCHER_%d", time.Now().Unix())
	}

	start += len("<VOUCHERNUMBER>")
	end := strings.Index(response[start:], "</VOUCHERNUMBER>")
	if end == -1 {
		return fmt.Sprintf("VOUCHER_%d", time.Now().Unix())
	}

	return response[start : start+end]
}
