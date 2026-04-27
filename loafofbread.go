package piscine

func LoafOfBread(str string) string {

    // Step 1: remove all spaces from the string
    clean := ""
    for _, ch := range str {
        if ch != ' ' {
            clean += string(ch)
        }
    }

    // Step 2: if less than 5 characters → invalid
    if len(clean) < 5 {
        return "Invalid Output\n"
    }

    result := ""
    i := 0

    // Step 3: loop — take 5, skip 1, repeat
    for i < len(clean) {

        // collect up to 5 characters
        end := i + 5
        if end > len(clean) {
            end = len(clean) // don't go past the end
        }
        result += clean[i:end] + "\n"

        // skip 1 character after the 5
        i = end + 1
    }

    return result
}