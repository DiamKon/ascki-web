const welcome = document.getElementById("welcome");
const login = document.getElementById("login");

// Ελέγχουμε ΑΜΕΣΩΣ αν πρέπει να είναι κρυμμένο
if (sessionStorage.getItem("welcomeHidden") === "true") {
    welcome.classList.add("hidden-welcome");
}

login.addEventListener("click", () => {
    // 1. Ξεκινάει το animation της μετατόπισης (Transform)
    welcome.style.transform = "translateY(-100%)";
    
    // 2. Αποθηκεύουμε την επιλογή για το refresh
    sessionStorage.setItem("welcomeHidden", "true");
    
    // 3. Μετά το animation, το εξαφανίζουμε τελείως
    setTimeout(() => {
        welcome.classList.add("hidden-welcome");
    }, 800); // Όσο διαρκεί το transition σου
});

// Το κουμπί Clear (παραμένει ίδιο)
const clearBtn = document.getElementById("clear-btn");
clearBtn.addEventListener("click", () => {
    const output = document.getElementById("text1");
    const hint = document.querySelector(".hint");
    if (output) output.style.display = "none";
    if (hint) hint.style.display = "block";
});
const colorPicker = document.getElementById("colorPicker");
const asciiOutput = document.getElementById("text1");

// Αλλάζει το χρώμα αμέσως μόλις διαλέξεις από το picker
colorPicker.addEventListener("input", (e) => {
    if (asciiOutput) {
        asciiOutput.style.color = e.target.value;
        asciiOutput.style.borderColor = e.target.value + "80"; // Προαιρετικά αλλάζει και το border με λίγο transparency
    }
});
