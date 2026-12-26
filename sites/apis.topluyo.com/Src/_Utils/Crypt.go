/*
*/
// Encrypt encrypts data with password using AES-256-CBC with checksum
func Encrypt(data, password string) (string, error) {
	// Create password hash using SHA256
	hasher := sha256.New()
	hasher.Write([]byte(password))
	passwordHash := hasher.Sum(nil)

	// Create 16-byte zero IV
	iv := make([]byte, 16)

	// Create checksum (first 4 characters of MD5 hash)
	md5Hasher := md5.New()
	md5Hasher.Write([]byte(data))
	checksum := hex.EncodeToString(md5Hasher.Sum(nil))[:4]
	dataWithChecksum := checksum + data

	// Create AES cipher
	block, err := aes.NewCipher(passwordHash)
	if err != nil {
		return "", err
	}

	// Pad data to be multiple of block size
	dataBytes := []byte(dataWithChecksum)
	padding := aes.BlockSize - len(dataBytes)%aes.BlockSize
	for i := 0; i < padding; i++ {
		dataBytes = append(dataBytes, byte(padding))
	}

	// Create CBC mode
	mode := cipher.NewCBCEncrypter(block, iv)

	// Encrypt
	encrypted := make([]byte, len(dataBytes))
	mode.CryptBlocks(encrypted, dataBytes)

	// Return base64 encoded result
	return base64.StdEncoding.EncodeToString(encrypted), nil
}

// Decrypt decrypts data with password using AES-256-CBC with checksum verification
func Decrypt(data, password string) (string, error) {
	// Create password hash using SHA256
	hasher := sha256.New()
	hasher.Write([]byte(password))
	passwordHash := hasher.Sum(nil)

	// Create 16-byte zero IV
	iv := make([]byte, 16)

	// Decode base64 data
	encryptedData, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return "", err
	}

	// Create AES cipher
	block, err := aes.NewCipher(passwordHash)
	if err != nil {
		return "", err
	}

	// Create CBC mode
	mode := cipher.NewCBCDecrypter(block, iv)

	// Decrypt
	decrypted := make([]byte, len(encryptedData))
	mode.CryptBlocks(decrypted, encryptedData)

	// Remove padding
	if len(decrypted) == 0 {
		return "", fmt.Errorf("decrypted data is empty")
	}

	padding := int(decrypted[len(decrypted)-1])
	if padding > len(decrypted) || padding == 0 {
		return "", fmt.Errorf("invalid padding")
	}

	decrypted = decrypted[:len(decrypted)-padding]

	// Extract checksum and message
	if len(decrypted) < 4 {
		return "", fmt.Errorf("decrypted data too short")
	}

	checksum := string(decrypted[:4])
	message := string(decrypted[4:])

	// Verify checksum
	md5Hasher := md5.New()
	md5Hasher.Write([]byte(message))
	expectedChecksum := hex.EncodeToString(md5Hasher.Sum(nil))[:4]

	if checksum != expectedChecksum {
		return "", fmt.Errorf("checksum verification failed")
	}

	return message, nil
}


func random_hex(digit int) string {
	if digit%2 != 0 {
		digit++ // hex string needs even number of digits (2 hex chars per byte)
	}
	
	bytes := make([]byte, digit/2)
	_, err := rand.Read(bytes)
	if err != nil {
		panic(err)
	}
	return hex.EncodeToString(bytes)[:digit]
}

func md5_hash(text string) string {
	hash := md5.Sum([]byte(text))
	return hex.EncodeToString(hash[:])
}

const (
	argon2Time    uint32 = 3
	argon2Memory  uint32 = 64 * 1024
	argon2Threads uint8  = 2
	argon2SaltLen        = 16
	argon2KeyLen  uint32 = 32
)

func legacy_md5_user_pass(text string, salt string) string {
	return md5_hash(salt + "OGUZ_ATAM_DEDi_Ki:" + text + "GöK ÇADIR GüNEŞ Bayrak OLSUN! 1071 Den beri bu topraklardayız! Bin yıl daha buradayız!")
}

func hash_user_pass(text string) string {
	salt := make([]byte, argon2SaltLen)
	if _, err := crand.Read(salt); err != nil {
		panic(err)
	}
	key := argon2.IDKey([]byte(text), salt, argon2Time, argon2Memory, argon2Threads, argon2KeyLen)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version,
		argon2Memory,
		argon2Time,
		argon2Threads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key),
	)
}

func verify_user_pass(plain string, stored string) (bool, bool) {
	if stored == "" {
		return false, false
	}
	if strings.HasPrefix(stored, "$argon2id$") {
		return verify_argon2id(plain, stored), false
	}
	salted := legacy_md5_user_pass(plain, USER_PASS_SALT)
	if len(stored) == len(salted) && subtle.ConstantTimeCompare([]byte(stored), []byte(salted)) == 1 {
		return true, true
	}
	if USER_PASS_SALT != "" {
		unsalted := legacy_md5_user_pass(plain, "")
		if len(stored) == len(unsalted) && subtle.ConstantTimeCompare([]byte(stored), []byte(unsalted)) == 1 {
			return true, true
		}
	}
	return false, false
}

func verify_argon2id(plain string, encoded string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false
	}
	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return false
	}
	var memory, iterations uint32
	var parallelism uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &iterations, &parallelism); err != nil {
		return false
	}
	if memory == 0 || iterations == 0 || parallelism == 0 {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil || len(salt) == 0 {
		return false
	}
	expected, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(expected) == 0 {
		return false
	}
	computed := argon2.IDKey([]byte(plain), salt, iterations, memory, parallelism, uint32(len(expected)))
	return subtle.ConstantTimeCompare(computed, expected) == 1
}

func generate_session_hash(userID int) string {
	// similar to PHP uniqid with randomness
	seed := fmt.Sprintf("sess_%d_%d_%d", userID, time.Now().UnixNano(), rand.Int())
	hash := sha256.Sum256([]byte(seed))
	return hex.EncodeToString(hash[:])
}


