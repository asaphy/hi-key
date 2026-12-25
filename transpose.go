package main

import "strings"

var sharpNames = []string{"C", "C#", "D", "D#", "E", "F", "F#", "G", "G#", "A", "A#", "B"}
var flatNames = []string{"C", "Db", "D", "Eb", "E", "F", "Gb", "G", "Ab", "A", "Bb", "B"}

var naturalPitches = map[byte]int{'C': 0, 'D': 2, 'E': 4, 'F': 5, 'G': 7, 'A': 9, 'B': 11}

// splitChord splits a chord such as "F#m" into its root pitch (0-11, C = 0)
// and its suffix ("m").
func splitChord(chord string) (pitch int, suffix string, ok bool) {
	if chord == "" {
		return 0, "", false
	}
	pitch, ok = naturalPitches[chord[0]]
	if !ok {
		return 0, "", false
	}
	suffix = chord[1:]
	if strings.HasPrefix(suffix, "#") {
		return (pitch + 1) % 12, suffix[1:], true
	}
	if strings.HasPrefix(suffix, "b") {
		return (pitch + 11) % 12, suffix[1:], true
	}
	return pitch, suffix, true
}

// normalizeNote accepts a note in any case ("bb", "F#") and returns it as "Bb", "F#".
func normalizeNote(note string) (string, bool) {
	if note == "" {
		return "", false
	}
	note = strings.ToUpper(note[:1]) + strings.ToLower(note[1:])
	_, suffix, ok := splitChord(note)
	return note, ok && suffix == ""
}

// usesFlats decides how to spell a transposed song. Asking with a sharp gives
// sharps; otherwise the spelling follows the new key's signature.
func usesFlats(highNote string, keyPitch int, minor bool) bool {
	if strings.HasSuffix(highNote, "#") {
		return false
	}
	if minor {
		keyPitch = (keyPitch + 3) % 12 // relative major
	}
	switch keyPitch {
	case 1, 3, 5, 8, 10: // Db, Eb, F, Ab, Bb
		return true
	case 6: // F# and Gb are equally common
		return strings.HasSuffix(highNote, "b")
	}
	return false
}

// transposeSong moves song so that its highest note becomes highNote, which
// must already be normalized.
func transposeSong(song Song, highNote string) Song {
	from, _, _ := splitChord(song.HighNote)
	to, _, _ := splitChord(highNote)
	steps := (to - from + 12) % 12

	keyPitch, keySuffix, _ := splitChord(song.Key)
	chordPitch, chordSuffix, _ := splitChord(song.FirstChord)
	keyPitch = (keyPitch + steps) % 12
	chordPitch = (chordPitch + steps) % 12

	names := sharpNames
	if usesFlats(highNote, keyPitch, keySuffix == "m") {
		names = flatNames
	}

	song.HighNote = highNote
	song.Key = names[keyPitch] + keySuffix
	song.FirstChord = names[chordPitch] + chordSuffix
	return song
}
