package main

import (
"fmt"
"log"
"net/http"
)

const htmlPage = `
<!DOCTYPE html>
<html lang="ru">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>Focmuse</title>
<link rel="preconnect" href="https://fonts.googleapis.com">
<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
<link href="https://fonts.googleapis.com/css2?family=PT+Serif:ital,wght@0,400;0,700;1,400;1,700&display=swap" rel="stylesheet">
<script src="https://unpkg.com/@phosphor-icons/web"></script>

<style>
* { box-sizing: border-box; margin: 0; padding: 0; }
body {
font-family: 'PT Serif', serif;
background-color: #050000;
background-image:
radial-gradient(circle at 5% 90%, rgba(180, 0, 0, 0.5) 0%, transparent 40%),
radial-gradient(circle at 95% 90%, rgba(180, 0, 0, 0.5) 0%, transparent 40%);
background-attachment: fixed;
color: #ffffff;
min-height: 100vh;
padding: 30px 40px;
}
header {
display: flex; justify-content: space-between; align-items: center;
margin-bottom: 40px; max-width: 1400px; margin-left: auto; margin-right: auto;
}
.logo { display: flex; align-items: center; gap: 15px; font-size: 32px; font-weight: 700; font-style: italic; letter-spacing: 1px; }
.logo i { color: #ff0000; font-size: 36px; text-shadow: 0 0 20px rgba(255, 0, 0, 0.8); }
.fav-btn-top {
background: rgba(20, 0, 0, 0.6); border: 1px solid rgba(255, 255, 255, 0.2);
color: white; padding: 10px 20px; border-radius: 30px;
font-family: 'PT Serif', serif; font-size: 16px; cursor: pointer;
display: flex; align-items: center; gap: 10px; transition: 0.3s;
}
.fav-btn-top:hover { background: rgba(255, 0, 0, 0.2); border-color: #ff0000; }

.dashboard { display: grid; grid-template-columns: 260px 1fr 300px; gap: 30px; max-width: 1400px; margin: 0 auto; }
.sidebar-title { font-size: 22px; font-weight: 400; margin-bottom: 20px; padding-left: 10px; font-style: italic; }
.modes-list { display: flex; flex-direction: column; gap: 12px; }

.btn-mode {
background: rgba(20, 0, 0, 0.4); border: 1px solid rgba(255, 255, 255, 0.1);
color: rgba(255, 255, 255, 0.8); padding: 15px 20px; border-radius: 15px;
font-family: 'PT Serif', serif; font-size: 16px; cursor: pointer;
display: flex; align-items: center; gap: 15px; transition: 0.3s; text-align: left;
}
.btn-mode i { font-size: 20px; }
.btn-mode:hover, .btn-mode.active {
background: linear-gradient(90deg, rgba(100,0,0,0.3) 0%, rgba(20,0,0,0.8) 100%);
border-color: rgba(255, 0, 0, 0.6); color: #ffffff; box-shadow: 0 0 15px rgba(255, 0, 0, 0.2);
}
.btn-mode.active i { color: #ff0000; }

.center-panel { display: flex; flex-direction: column; gap: 30px; }
.timer-card {
background: linear-gradient(135deg, rgba(30, 0, 0, 0.7) 0%, rgba(10, 0, 0, 0.9) 100%);
border: 1px solid rgba(255, 0, 0, 0.2); border-radius: 20px;
padding: 50px 30px; text-align: center; position: relative;
box-shadow: 0 10px 40px rgba(0, 0, 0, 0.6); overflow: hidden;
}
.timer-card::before {
content: ''; position: absolute; top: 0; left: 0; right: 0; bottom: 0;
background: radial-gradient(circle at 50% 50%, rgba(255,0,0,0.15) 0%, transparent 60%);
pointer-events: none;
}
.phase-text { font-size: 14px; text-transform: uppercase; letter-spacing: 3px; color: rgba(255, 255, 255, 0.7); margin-bottom: 5px; }
.timer-display { font-size: 110px; font-weight: 700; font-style: italic; line-height: 1; margin-bottom: 30px; text-shadow: 0 0 40px rgba(255, 255, 255, 0.3); }

.timer-controls { display: flex; justify-content: center; gap: 15px; flex-wrap: wrap; }
.btn-primary, .btn-secondary, .btn-settings {
padding: 15px 30px; border-radius: 30px; font-family: 'PT Serif', serif;
font-size: 18px; cursor: pointer; display: flex; align-items: center; gap: 10px; transition: 0.3s;
}
.btn-primary { background: linear-gradient(90deg, #ff0000, #b30000); border: none; color: white; font-weight: 700; box-shadow: 0 0 20px rgba(255, 0, 0, 0.5); }
.btn-primary:hover { box-shadow: 0 0 35px rgba(255, 0, 0, 0.8); transform: scale(1.05); }
.btn-secondary, .btn-settings { background: rgba(20, 0, 0, 0.6); border: 1px solid rgba(255, 255, 255, 0.3); color: white; }
.btn-secondary:hover, .btn-settings:hover { background: rgba(255, 255, 255, 0.1); }

.playlist-card, .favorites-card {
background: rgba(15, 0, 0, 0.6); border: 1px solid rgba(255, 255, 255, 0.1);
border-radius: 20px; padding: 20px 25px;
}
.card-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 20px; padding: 0 5px; }
.card-header h3 { font-size: 20px; font-weight: 700; font-style: italic; display: flex; align-items: center; gap: 10px; }

.track-list, .fav-list { list-style: none; }
.track-list li, .fav-list li {
display: flex; align-items: center; padding: 12px 15px; border-radius: 10px;
cursor: pointer; transition: 0.2s; margin-bottom: 5px; font-size: 16px;
}
.track-list li:hover, .fav-list li:hover { background: rgba(255, 255, 255, 0.05); }
.track-list li.playing { background: linear-gradient(90deg, rgba(255,0,0,0.2) 0%, rgba(20,0,0,0.3) 100%); color: #ff0000; }
.track-list li.playing .track-name { color: #ffffff; }
.track-icon { margin-right: 15px; font-size: 20px; color: rgba(255, 255, 255, 0.5); }
.track-list li.playing .track-icon { color: #ff0000; }
.track-name { flex-grow: 1; }
.track-time { font-size: 14px; color: rgba(255, 255, 255, 0.5); margin-right: 15px; }

.fav-star { font-size: 20px; color: rgba(255, 255, 255, 0.2); cursor: pointer; transition: 0.2s; }
.fav-star:hover { color: rgba(255, 255, 255, 0.6); }
.fav-star.active { color: #ff0000; text-shadow: 0 0 10px rgba(255, 0, 0, 0.5); }

.fav-list li { justify-content: space-between; }
.fav-list .track-info { display: flex; align-items: center; gap: 15px; }
.heart-icon { color: #ff0000; font-size: 20px; cursor: pointer; transition: 0.2s; }
.heart-icon:hover { transform: scale(1.2); }
#audio-player { display: none; }

@media (max-width: 1100px) {
.dashboard { grid-template-columns: 250px 1fr; }
.favorites-card { display: none; }
}
@media (max-width: 768px) {
.dashboard { grid-template-columns: 1fr; }
.timer-display { font-size: 80px; }
body { padding: 15px; }
}
</style>
</head>
<body>
<header>
<div class="logo"><i class="ph-fill ph-sparkle"></i> Focmuse</div>
<button class="fav-btn-top" onclick="switchMode('favorites')"><i class="ph ph-heart"></i> Избранное</button>
</header>

<div class="dashboard">
<aside>
<h2 class="sidebar-title">Режимы</h2>
<div class="modes-list" id="modes-container">
<button class="btn-mode active" data-mode="reading"><i class="ph ph-book-open"></i> Чтение</button>
<button class="btn-mode" data-mode="memorization"><i class="ph ph-laptop"></i> Заучивание</button>
<button class="btn-mode" data-mode="focus"><i class="ph ph-flask"></i> Фокус</button>
<button class="btn-mode" data-mode="concentration"><i class="ph ph-chart-bar"></i> Концентрация</button>
<button class="btn-mode" data-mode="creative"><i class="ph ph-palette"></i> Творчество</button>
<button class="btn-mode" data-mode="relaxation"><i class="ph ph-music-notes"></i> Расслабление</button>
</div>
</aside>

<section class="center-panel">
<div class="timer-card">
<div class="phase-text" id="phase-text">Время работы</div>
<div class="timer-display" id="timer-display">25:00</div>
<div class="timer-controls">
<button class="btn-primary" id="start-timer"><i class="ph-fill ph-play"></i> Старт</button>
<button class="btn-secondary" id="reset-timer"><i class="ph ph-arrows-clockwise"></i> Сброс</button>
<button class="btn-settings" id="settings-timer"><i class="ph ph-gear"></i> Настроить</button>
</div>
</div>

<div class="playlist-card">
<div class="card-header">
<h3><i class="ph ph-music-note"></i> Плейлист</h3>
</div>
<ul class="track-list" id="track-list"></ul>
</div>
</section>

<aside class="favorites-card">
<div class="card-header">
<h3><i class="ph ph-sparkle" style="color: #ff0000;"></i> Избранное</h3>
</div>
<ul class="fav-list" id="fav-list"></ul>
</aside>
</div>

<audio id="audio-player" controls></audio>

<script>
let tracks = [];
let favorites = JSON.parse(localStorage.getItem('focusmuse_favs')) || [];
let currentMode = localStorage.getItem('focusmuse_mode') || 'reading';
let lastWorkMode = 'reading';

const audioPlayer = document.getElementById('audio-player');
const trackListEl = document.getElementById('track-list');
const favListEl = document.getElementById('fav-list');
const phaseText = document.getElementById('phase-text');
const timerDisplay = document.getElementById('timer-display');

let workTime = 1500; // 25 минут по умолчанию
let breakTime = 300;

let timeLeft = localStorage.getItem('focusmuse_time') ? parseInt(localStorage.getItem('focusmuse_time')) : workTime;
let isWorkPhase = localStorage.getItem('focusmuse_phase') !== 'break';
let timerInterval = null;

async function loadTracks() {
try {
const response = await fetch('tracks.json');
tracks = await response.json();
renderApp();
} catch (error) {
console.log("Ошибка загрузки tracks.json", error);
alert("Не удалось загрузить tracks.json. Проверьте, что файл существует и в нем нет ошибок.");
}
}

function renderApp() {
renderModes();
renderPlaylist();
renderFavorites();
updatePhaseUI(false);
}

function renderModes() {
document.querySelectorAll('.btn-mode').forEach(btn => {
if (btn.dataset.mode === currentMode) btn.classList.add('active');
else btn.classList.remove('active');
});
}

function renderPlaylist() {
trackListEl.innerHTML = '';
let filtered = currentMode === 'favorites' ? tracks.filter(t => favorites.includes(t.file)) : tracks.filter(t => t.mode === currentMode);

if (filtered.length === 0) {
trackListEl.innerHTML = '<li style="justify-content:center; color: rgba(255,255,255,0.4);"><i>Нет треков для этого режима</i></li>';
return;
}

filtered.forEach(track => {
const li = document.createElement('li');
const min = Math.floor(track.seconds / 60);
const sec = (track.seconds % 60).toString().padStart(2, '0');
const isPlaying = audioPlayer.src.includes(track.file);

if (isPlaying) li.classList.add('playing');

const isFav = favorites.includes(track.file);
const starClass = isFav ? 'ph-fill ph-star fav-star active' : 'ph ph-star fav-star';

let content = '<i class="ph ph-music-note track-icon"></i>';
content += '<span class="track-name">' + track.title + '</span>';
content += '<span class="track-time">' + min + ':' + sec + '</span>';
content += '<i class="' + starClass + '" onclick="toggleFavorite(event, \'' + track.file + '\')"></i>';

li.innerHTML = content;

li.onclick = (e) => {
if (e.target.classList.contains('fav-star')) return;
audioPlayer.src = track.file;
audioPlayer.play().catch(e => console.log("Файл не найден"));
renderPlaylist();
};
trackListEl.appendChild(li);
});
}

function renderFavorites() {
favListEl.innerHTML = '';
if (favorites.length === 0) {
favListEl.innerHTML = '<li style="justify-content:center; color: rgba(255,255,255,0.4);"><i>Пока пусто</i></li>';
return;
}

const favTracks = tracks.filter(t => favorites.includes(t.file));

favTracks.forEach(track => {
const li = document.createElement('li');
let content = '<div class="track-info"><i class="ph ph-music-note" style="color: rgba(255,255,255,0.5);"></i><span>' + track.title + '</span></div>';
content += '<i class="ph-fill ph-heart heart-icon" onclick="toggleFavorite(event, \'' + track.file + '\')"></i>';

li.innerHTML = content;
li.onclick = (e) => {
if(e.target.classList.contains('heart-icon')) return;
audioPlayer.src = track.file;
audioPlayer.play().catch(e => console.log("Ошибка"));
};
favListEl.appendChild(li);
});
}

window.toggleFavorite = function(event, file) {
event.stopPropagation();
if (favorites.includes(file)) {
favorites = favorites.filter(f => f !== file);
} else {
favorites.push(file);
}
localStorage.setItem('focusmuse_favs', JSON.stringify(favorites));
renderFavorites();
renderPlaylist();
};

window.switchMode = function(mode) {
currentMode = mode;
if (mode !== 'break' && mode !== 'favorites') lastWorkMode = mode;
localStorage.setItem('focusmuse_mode', currentMode);
renderApp();
}

document.querySelectorAll('.btn-mode').forEach(btn => {
btn.onclick = (e) => switchMode(e.currentTarget.dataset.mode);
});

// Настройка таймера
document.getElementById('settings-timer').onclick = () => {
let mins = prompt("Введите время работы в минутах (по умолчанию 25):", Math.floor(workTime / 60));
if (mins !== null && !isNaN(mins) && mins > 0) {
workTime = parseInt(mins) * 60;
if (isWorkPhase) {
timeLeft = workTime;
updateTimerDisplay();
}
alert("Время работы установлено: " + mins + " мин.");
} else if (mins !== null) {
alert("Пожалуйста, введите корректное число больше 0.");
}
};

function updatePhaseUI(resetTime = true) {
if (isWorkPhase) {
phaseText.textContent = "Время работы";
if(resetTime) timeLeft = workTime;
} else {
phaseText.textContent = "Время отдыха";
if(resetTime) timeLeft = breakTime;
}
localStorage.setItem('focusmuse_phase', isWorkPhase ? 'work' : 'break');
updateTimerDisplay();
}

function updateTimerDisplay() {
const m = Math.floor(timeLeft / 60).toString().padStart(2, '0');
const s = (timeLeft % 60).toString().padStart(2, '0');
timerDisplay.textContent = m + ':' + s;
localStorage.setItem('focusmuse_time', timeLeft);
}

document.getElementById('start-timer').onclick = function() {
if (timerInterval) {
clearInterval(timerInterval);
timerInterval = null;
this.innerHTML = '<i class="ph-fill ph-play"></i> Старт';
} else {
this.innerHTML = '<i class="ph-fill ph-pause"></i> Пауза';
timerInterval = setInterval(() => {
if (timeLeft > 0) {
timeLeft--;
updateTimerDisplay();
} else {
clearInterval(timerInterval);
timerInterval = null;
this.innerHTML = '<i class="ph-fill ph-play"></i> Старт';

if (isWorkPhase) {
alert("Время работы вышло! Отдых 5 минут.");
isWorkPhase = false;
currentMode = 'relaxation';
} else {
alert("Отдых окончен! Возвращаемся к работе.");
isWorkPhase = true;
currentMode = lastWorkMode;
}
updatePhaseUI();
renderModes();
renderPlaylist();
}
}, 1000);
}
};

document.getElementById('reset-timer').onclick = () => {
clearInterval(timerInterval);
timerInterval = null;
document.getElementById('start-timer').innerHTML = '<i class="ph-fill ph-play"></i> Старт';
isWorkPhase = true;
currentMode = lastWorkMode;
localStorage.setItem('focusmuse_mode', currentMode);
renderApp();
updatePhaseUI(true);
};

loadTracks();
</script>
</body>
</html>
`

func main() {
http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
if r.URL.Path == "/" || r.URL.Path == "/index.html" {
w.Header().Set("Content-Type", "text/html; charset=utf-8")
fmt.Fprint(w, htmlPage)
return
}
http.ServeFile(w, r, "."+r.URL.Path)
})

fmt.Println("Сервер запущен по адресу: http://localhost:8080")
err := http.ListenAndServe(":8080", nil)
if err != nil {
log.Fatal("Ошибка запуска сервера: ", err)
}
}