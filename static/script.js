window.addEventListener("load", () => {
    const welc = document.getElementById("welc");
    const welcome = document.getElementById("welcome");

    // Animation εκκίνησης
    if (!sessionStorage.getItem("visited")) {
        setTimeout(() => {
            welc.style.opacity = '1';
            welc.style.transform = "translateY(0)";
        }, 300);

        setTimeout(() => {
            welcome.style.top = "-100%";
            sessionStorage.setItem("visited", "true");
        }, 2200);
    } else {
        welcome.style.display = "none";
    }

    // Το κουμπί Clear σβήνει και το ASCII art
    const clearBtn = document.getElementById("clear-btn");
    clearBtn.addEventListener("click", () => {
        const output = document.getElementById("text1");
        const hint = document.querySelector(".hint");
        if (output) output.style.display = "none";
        if (hint) hint.style.display = "block";
    });
});
