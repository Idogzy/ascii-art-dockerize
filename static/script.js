function hexToRgb(hex) {
  const h = hex.replace('#', '');
  return {
    r: parseInt(h.substring(0, 2), 16),
    g: parseInt(h.substring(2, 4), 16),
    b: parseInt(h.substring(4, 6), 16),
  };
}

function rgbStr(r, g, b) {
  return `${r}, ${g}, ${b}`;
}

function darken(r, g, b, factor) {
  return {
    r: Math.round(r * factor),
    g: Math.round(g * factor),
    b: Math.round(b * factor),
  };
}

function lighten(r, g, b, factor) {
  return {
    r: Math.min(255, Math.round(r + (255 - r) * factor)),
    g: Math.min(255, Math.round(g + (255 - g) * factor)),
    b: Math.min(255, Math.round(b + (255 - b) * factor)),
  };
}

const themes = {
  lavender: ['#bdcfff', '#b8c0ff', '#c8b6fe', '#e7c5ff', '#fed5ff'],
  sand: ['#d3a373', '#faedcd', '#fef9e1', '#e9edca', '#cdd5ae'],
  stone: ['#edeee9', '#d6ccc2', '#f5ebe1', '#e3d5ca', '#d7bdb0'],
  pastel: ['#ff99c8', '#fcf5bf', '#d0f4e0', '#a8defa', '#e8c0fc'],
  peach: ['#ffc69e', '#fadbc6', '#f8edeb', '#fed5cd', '#feb4a7'],
  cotton: ['#a2d2ff', '#bde0fe', '#ffaecc', '#ffc8dd', '#cbb5d9'],
};

function applyTheme(name) {
  const colors = themes[name];
  if (!colors) return;

  const c1 = hexToRgb(colors[0]);
  const c2 = hexToRgb(colors[1]);
  const c3 = hexToRgb(colors[2]);
  const c4 = hexToRgb(colors[3]);
  const c5 = hexToRgb(colors[4]);

  const isDark = document.body.classList.contains('dark-mode');

  if (isDark) {
    const d1 = darken(c1.r, c1.g, c1.b, 0.5);
    const d2 = darken(c2.r, c2.g, c2.b, 0.55);
    const d3 = darken(c3.r, c3.g, c3.b, 0.35);
    const d4 = darken(c4.r, c4.g, c4.b, 0.6);
    const d5 = darken(c5.r, c5.g, c5.b, 0.4);

    const l1 = lighten(d1.r, d1.g, d1.b, 0.3);
    const l5 = lighten(d5.r, d5.g, d5.b, 0.3);

    const imp = 'important';
    const el = document.body;
    el.style.setProperty('--bg-main', `rgb(${d5.r}, ${d5.g}, ${d5.b})`, imp);
    el.style.setProperty('--bg-card', `rgba(${rgbStr(d4.r, d4.g, d4.b)}, 0.6)`, imp);
    el.style.setProperty('--bg-control', `rgb(${d1.r}, ${d1.g}, ${d1.b})`, imp);
    el.style.setProperty('--bg-element', `rgb(${d3.r}, ${d3.g}, ${d3.b})`, imp);
    el.style.setProperty('--bg-input', `rgba(0, 0, 0, 0.2)`, imp);
    el.style.setProperty('--bg-radio', `rgba(0, 0, 0, 0.4)`, imp);
    el.style.setProperty('--bg-result', `rgba(${rgbStr(d5.r, d5.g, d5.b)}, 0.4)`, imp);
    el.style.setProperty('--border-card', `rgba(255, 255, 255, 0.1)`, imp);
    el.style.setProperty('--border-result', `rgba(255, 255, 255, 0.1)`, imp);
    el.style.setProperty('--shadow-light', `rgb(${l5.r}, ${l5.g}, ${l5.b})`, imp);
    el.style.setProperty('--shadow-dark', `rgb(${d5.r}, ${d5.g}, ${d5.b})`, imp);
    el.style.setProperty('--text-dark', `rgb(${c3.r}, ${c3.g}, ${c3.b})`, imp);
    el.style.setProperty('--text-btn', `rgb(${d1.r}, ${d1.g}, ${d1.b})`, imp);
  } else {
    const s5 = darken(c5.r, c5.g, c5.b, 0.7);
    const t1 = darken(c1.r, c1.g, c1.b, 0.35);

    const imp = 'important';
    const el = document.body;
    el.style.setProperty('--bg-main', `rgb(${c5.r}, ${c5.g}, ${c5.b})`, imp);
    el.style.setProperty('--bg-card', `rgba(${rgbStr(c4.r, c4.g, c4.b)}, 0.45)`, imp);
    el.style.setProperty('--bg-control', `rgb(${c4.r}, ${c4.g}, ${c4.b})`, imp);
    el.style.setProperty('--bg-element', `rgb(${c3.r}, ${c3.g}, ${c3.b})`, imp);
    el.style.setProperty('--bg-input', `rgba(${rgbStr(c4.r, c4.g, c4.b)}, 0.5)`, imp);
    el.style.setProperty('--bg-radio', `rgba(0, 0, 0, 0.05)`, imp);
    el.style.setProperty('--bg-result', `rgba(${rgbStr(c4.r, c4.g, c4.b)}, 0.3)`, imp);
    el.style.setProperty('--border-card', `rgba(255, 255, 255, 0.4)`, imp);
    el.style.setProperty('--border-result', `rgba(255, 255, 255, 0.4)`, imp);
    el.style.setProperty('--shadow-light', `rgb(255, 255, 255)`, imp);
    el.style.setProperty('--shadow-dark', `rgb(${s5.r}, ${s5.g}, ${s5.b})`, imp);
    el.style.setProperty('--text-dark', `rgb(${t1.r}, ${t1.g}, ${t1.b})`, imp);
    el.style.setProperty('--text-btn', `rgb(${t1.r}, ${t1.g}, ${t1.b})`, imp);
  }
}

// Theme toggle
const themeToggle = document.getElementById('themeToggle');
const body = document.body;

if (localStorage.getItem("darkMode") === "true") {
  body.classList.add('dark-mode');
  themeToggle.checked = true;
}

themeToggle.addEventListener('change', () => {
  if (themeToggle.checked) {
    body.classList.add('dark-mode');
    localStorage.setItem("darkMode", "true");
  } else {
    body.classList.remove('dark-mode');
    localStorage.setItem("darkMode", "false");
  }
  applyTheme(currentThemeVal);
});

// Theme dropdown
const themeDropdown = document.getElementById('themeDropdown');
const themeSelected = document.getElementById('themeSelected');
const themeOptions = document.getElementById('themeOptions');
let currentThemeVal = localStorage.getItem("theme") || "sand";

const savedLabel = themeOptions.querySelector(`[data-theme="${currentThemeVal}"]`);
if (savedLabel) themeSelected.textContent = savedLabel.textContent;
applyTheme(currentThemeVal);

themeSelected.addEventListener('click', () => {
  themeDropdown.classList.toggle('active');
});

themeOptions.querySelectorAll('.dropdown-option').forEach(opt => {
  opt.addEventListener('click', () => {
    themeSelected.textContent = opt.textContent;
    currentThemeVal = opt.getAttribute('data-theme');
    localStorage.setItem("theme", currentThemeVal);
    themeDropdown.classList.remove('active');
    applyTheme(currentThemeVal);
  });
});

document.addEventListener('click', (e) => {
  if (!themeDropdown.contains(e.target)) {
    themeDropdown.classList.remove('active');
  }
});

// Color dropdown
const dropdown = document.getElementById('customDropdown');
const selected = document.getElementById('dropdownSelected');
const hiddenInput = document.getElementById('colorInput');
const optionsList = document.querySelectorAll('#customDropdown .dropdown-option');

selected.addEventListener('click', () => {
  dropdown.classList.toggle('active');
});

optionsList.forEach(option => {
  option.addEventListener('click', () => {
    selected.textContent = option.textContent;
    const selectedColor = option.getAttribute('data-value');
    hiddenInput.value = selectedColor;
    dropdown.classList.remove('green', 'blue', 'red', 'yellow', 'purple', 'orange');
    dropdown.classList.add(selectedColor);
    dropdown.classList.remove('active');
  });
});

document.addEventListener('click', (e) => {
  if (!dropdown.contains(e.target)) {
    dropdown.classList.remove('active');
  }
});
