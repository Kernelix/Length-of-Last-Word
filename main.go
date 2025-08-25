func lengthOfLastWord(s string) int {
    words := strings.Fields(s)
    lastWord := words[len(words)-1]
    return len(lastWord)
}




func dump(v interface{}) {//аналог вардампа пыхи
    b, err := json.MarshalIndent(v, "", "  ")
    if err != nil {
        fmt.Println("Error:", err)
        return
    }
    fmt.Println(string(b))
}
