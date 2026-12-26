/*
Create a new signal for sending realtime*/
func getDirectSignalSecret() string {
	if DIRECT_SIGNAL_SECRET != "" {
		return DIRECT_SIGNAL_SECRET
	}
	return loadConfigValue("DIRECT_SIGNAL_SECRET")
}

func Signal(group_id int, channel_id int, user_id int, message string) int {
	encoded := url.QueryEscape(message)
	targetURL := fmt.Sprintf("%s/!direct-signal?part=%d,%d,%d&message=%s",
		directSignalBaseURL, group_id, channel_id, user_id, encoded)

	req, err := http.NewRequest(http.MethodGet, targetURL, nil)
	if err != nil {
		fmt.Println("Error creating signal request:", err)
		return 0
	}
	if secret := getDirectSignalSecret(); secret != "" {
		req.Header.Set("X-Direct-Signal-Secret", secret)
	}

	resp, err := directSignalClient.Do(req)
	if err != nil {
		fmt.Println("Error sending signal:", err)
		return 0
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0
	}
	return 1
}


func Fetch(fetch_url string) string {
	resp, err := http.Get(fetch_url)
	if err != nil {
		fmt.Println("Error sending signal:", err)
		return ""
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("Error reading response:", err)
		return ""
	}

	return string(body)
}
