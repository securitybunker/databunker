package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image/png"
	"log"
	"net/http"
	"regexp"
	"time"

	"github.com/afocus/captcha"
	"github.com/gobuffalo/packr"
	"github.com/julienschmidt/httprouter"
	"github.com/securitybunker/databunker/src/utils"
)

var (
	comic        []byte
	captchaKey   = make([]byte, 16)
	regexCaptcha = regexp.MustCompile("^([a-zA-Z0-9]+):([0-9]+)$")
)

// newCaptcha issues a fresh captcha token so the login page can refresh it without a reload.
func (e mainEnv) newCaptcha(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	code, err := generateCaptcha()
	if err != nil {
		ReturnError(w, r, "Internal error", 500, err, nil)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(200)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok", "captchacode": code})
}

func (e mainEnv) showCaptcha(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	code := ps.ByName("code")
	if len(code) == 0 {
		err := errors.New("Bad captcha code")
		ReturnError(w, r, "Bad captcha code", 405, err, nil)
		return
	}
	s, err := decryptCaptcha(code)
	if err != nil {
		ReturnError(w, r, err.Error(), 405, err, nil)
		return
	}
	//box := packr.NewBox("../ui")
	//comic, err := box.Find("site/fonts/comic.ttf")
	//if err != nil {
	//  ReturnError(w, r, err.Error(), 405, err, nil)
	//  return
	//}
	cap := captcha.New()
	cap.SetSize(128, 64)
	cap.AddFontFromBytes(comic)
	img := cap.CreateCustom(s)
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(200)
	png.Encode(w, img)
}

func initCaptcha(h [16]byte) {
	var err error
	copy(captchaKey[:], h[:])
	box := packr.NewBox("../ui")
	comic, err = box.Find("site/fonts/comic.ttf")
	if err != nil {
		log.Fatalf("Failed to load font")
		return
	}
	//captchaKey = h
}

func generateCaptcha() (string, error) {
	code := utils.RandNum(6)
	//log.Printf("Generate captcha code: %d", code)
	now := int32(time.Now().Unix())
	s := fmt.Sprintf("%d:%d", code, now)
	plaintext := []byte(s)
	//log.Printf("Going to encrypt %s", plaintext)
	block, err := aes.NewCipher(captchaKey)
	if err != nil {
		log.Printf("error in aes.NewCipher %s", err)
		return "", err
	}
	aesgcm, err := cipher.NewGCM(block)
	if err != nil {
		log.Printf("error in cipher.NewGCM: %s", err)
		return "", err
	}
	// GCM requires a unique nonce per token; it is sent as the ciphertext prefix.
	nonce := make([]byte, aesgcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	ciphertext := aesgcm.Seal(nonce, nonce, []byte(plaintext), nil)
	result := hex.EncodeToString(ciphertext)
	//log.Printf("Encoded captcha: %s", result)
	//log.Printf("ciphertext : %s", result)
	return result, nil
}

func decryptCaptcha(data string) (string, error) {
	if len(data) > 128 {
		return "", errors.New("The captcha value is too long")
	}
	ciphertext, err := hex.DecodeString(data)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(captchaKey)
	if err != nil {
		return "", err
	}
	aesgcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	if len(ciphertext) < aesgcm.NonceSize() {
		return "", errors.New("The captcha value is too short")
	}
	nonce, ciphertext := ciphertext[:aesgcm.NonceSize()], ciphertext[aesgcm.NonceSize():]
	plaintext, err := aesgcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", err
	}
	match := regexCaptcha.FindStringSubmatch(string(plaintext))
	if len(match) != 3 {
		return "", errors.New("Failed to parse the captcha")
	}
	code := match[1]
	t := utils.Atoi(match[2])
	// check if time expired
	now := int32(time.Now().Unix())
	if now > (t + 120) {
		return "", errors.New("The captcha has expired")
	}
	if t > now {
		return "", errors.New("The captcha value is from the future")
	}
	return code, nil
}
