package main

import (
	"slices"
	"strconv"
	"strings"
)

// KBPS: the audio qualities offered on screen; 0 is the best the format gives.
var KBPS = []int{0, 320, 256, 192, 160, 128, 96, 64}

// TAXA: kbit/s ffmpeg really gives, measured: at its best and per kbps asked (0: no choice).
var TAXA = map[string]struct{ melhor, por float64 }{
	"mp3": {240, 1}, "m4a": {280, 1}, "ogg": {400, 0.85}, "opus": {96, 1}, "wma": {200, 1.1},
	"ac3": {192, 1}, "eac3": {192, 1}, "mp2": {256, 1}, "amr": {12.2, 0},
}

// SEM_PERDA: average size next to plain 16-bit sound, measured.
var SEM_PERDA = map[string]float64{"wav": 1, "aiff": 1, "au": 1, "flac": 0.95, "oga": 0.95,
	"alac": 0.98, "caf": 0.98, "tta": 0.92, "wv": 1.3}

// ENCODER: ffmpeg encoder for the formats yt-dlp would just copy, ignoring the kbps.
var ENCODER = map[string]string{"mp3": "libmp3lame", "m4a": "aac", "aac": "aac", "opus": "libopus",
	"ogg": "libvorbis", "vorbis": "libvorbis"}

// pesoCapa: average bytes the cover adds, measured; ogg and opus store it as text, a third bigger.
func pesoCapa(ext, site string) float64 {
	kb := 60.0
	if site == "YouTube" {
		kb = 350
	}
	if ext == "ogg" || ext == "opus" {
		kb *= 4.0 / 3
	}
	return kb * 1024
}

func nomeKbps(q int) string {
	if q == 0 {
		return tx("melhor")
	}
	return strconv.Itoa(q)
}

// kbpsDe: the kbps this format takes when q is asked; 0 when it has no such choice.
func kbpsDe(ext string, q int) int {
	if TAXA[ext].por == 0 {
		return 0
	}
	if ext == "wma" { // above this wmav2 writes files twice the size asked
		return min(q, 192)
	}
	return q
}

// taxaFonte: kbit/s of the site's own audio, 0 if it doesn't say.
func taxaFonte(f formato) float64 {
	if f.Abr == 0 && nada(f.Vcodec) {
		return f.Tbr
	}
	return f.Abr
}

// tamAudio predicts the bytes of an audio file made from f; 0 when unknown.
func tamAudio(ext string, q int, f formato, dur float64) float64 {
	copia := map[string][]string{"m4a": {"mp4a", "aac"}, "opus": {"opus"}, "mp3": {"mp3"}, "ogg": {"vorbis"}}
	taxa := float64(q) * TAXA[ext].por
	switch {
	case q > 0:
	case ext == "" || ext == "mka" || slices.ContainsFunc(copia[ext], func(c string) bool { return strings.HasPrefix(f.Acodec, c) }):
		if t := ou2(f.Filesize, f.FilesizeApprox); t > 0 && nada(f.Vcodec) {
			return t
		}
		taxa = taxaFonte(f)
	case SEM_PERDA[ext] > 0:
		taxa = ou2(f.Asr, 48000) * ou2(f.Canais, 2) * 16 / 1000 * SEM_PERDA[ext]
	default:
		taxa = TAXA[ext].melhor
	}
	return taxa * 125 * dur // kbit/s to bytes
}
