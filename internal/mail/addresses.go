package mail

import "strings"

func SplitEmails(value string) []string {
	raw := strings.Split(value, ",")
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		item = strings.TrimSpace(item)
		if item != "" {
			out = append(out, item)
		}
	}
	return out
}

func BuildRecipients(addresses []string) []map[string]any {
	out := make([]map[string]any, 0, len(addresses))
	for _, address := range addresses {
		out = append(out, map[string]any{
			"emailAddress": map[string]string{
				"address": address,
			},
		})
	}
	return out
}

func FormatEmail(addr EmailAddress) string {
	if addr.Name == "" {
		return addr.Address
	}
	return addr.Name + " <" + addr.Address + ">"
}

func FormatRecipient(rec *Recipient) string {
	if rec == nil {
		return ""
	}
	return FormatEmail(rec.EmailAddress)
}

func FormatRecipients(recs []Recipient) []string {
	out := make([]string, 0, len(recs))
	for _, rec := range recs {
		out = append(out, FormatEmail(rec.EmailAddress))
	}
	return out
}
