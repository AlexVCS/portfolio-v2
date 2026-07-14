package concepts

const baseCSS = `
@font-face{font-family:"Fraunces ACS";src:url('/fonts/fraunces.woff2') format('woff2');font-weight:300 900;font-style:normal;font-display:swap}
@font-face{font-family:"IBM Plex Sans ACS";src:url('/fonts/ibm-plex-sans-400.woff2') format('woff2');font-weight:400;font-style:normal;font-display:swap}
@font-face{font-family:"IBM Plex Sans ACS";src:url('/fonts/ibm-plex-sans-700.woff2') format('woff2');font-weight:600 800;font-style:normal;font-display:swap}
@font-face{font-family:"IBM Plex Mono ACS";src:url('/fonts/ibm-plex-mono-400.woff2') format('woff2');font-weight:400;font-style:normal;font-display:swap}
@font-face{font-family:"IBM Plex Mono ACS";src:url('/fonts/ibm-plex-mono-600.woff2') format('woff2');font-weight:500 700;font-style:normal;font-display:swap}
@font-face{font-family:"Syne ACS";src:url('/fonts/syne.woff2') format('woff2');font-weight:400 800;font-style:normal;font-display:swap}
@font-face{font-family:"Archivo ACS";src:url('/fonts/archivo.woff2') format('woff2');font-weight:100 900;font-style:normal;font-display:swap}
@font-face{font-family:"Archivo Black ACS";src:url('/fonts/archivo-black.woff2') format('woff2');font-weight:400;font-style:normal;font-display:swap}
@font-face{font-family:"Bungee ACS";src:url('/fonts/bungee.woff2') format('woff2');font-weight:400;font-style:normal;font-display:swap}
@font-face{font-family:"Atkinson ACS";src:url('/fonts/atkinson-400.woff2') format('woff2');font-weight:400;font-style:normal;font-display:swap}
@font-face{font-family:"Atkinson ACS";src:url('/fonts/atkinson-700.woff2') format('woff2');font-weight:700;font-style:normal;font-display:swap}
@font-face{font-family:"Newsreader ACS";src:url('/fonts/newsreader.woff2') format('woff2');font-weight:300 700;font-style:normal;font-display:swap}
@font-face{font-family:"Spline Sans ACS";src:url('/fonts/spline-sans.woff2') format('woff2');font-weight:400 700;font-style:normal;font-display:swap}

*{box-sizing:border-box}
html{scroll-behavior:smooth}
body{margin:0;background:#f3efe4;color:#171716;text-rendering:optimizeLegibility;-webkit-font-smoothing:antialiased}
body,button{font-family:"IBM Plex Sans ACS",sans-serif}
a{color:inherit;text-decoration-thickness:.08em;text-underline-offset:.16em}
img{display:block;max-width:100%}
button,a{touch-action:manipulation}
:focus-visible{outline:3px solid #1662d4;outline-offset:4px}
.concept{min-height:100vh;overflow:hidden}
.concept h1,.concept h2,.concept h3,.concept p{margin-top:0}
.concept .social-list{display:flex;flex-wrap:wrap;gap:.65rem}
.concept .social-link{display:inline-flex;align-items:center;gap:.45rem;min-height:44px;text-decoration:none}
.concept .social-short{display:inline-grid;place-items:center}
.concept .tech-list{list-style:none;margin:0;padding:0;display:flex;flex-wrap:wrap}
.concept .project-actions{display:flex;flex-wrap:wrap;gap:.75rem}
.concept .project-link{display:inline-flex;gap:.45rem;align-items:center;justify-content:center;min-height:44px}
.concept .email-control{display:flex;align-items:center;flex-wrap:wrap;gap:1rem}
.concept .ui-copy-btn{min-height:44px;cursor:pointer}
.concept .resume-link{display:inline-flex;min-height:44px;align-items:center;gap:.4rem}

.review-switcher{position:fixed;z-index:500;left:50%;bottom:18px;transform:translateX(-50%);width:min(820px,calc(100% - 24px));min-height:64px;padding:9px 11px 9px 16px;border:1px solid rgba(255,255,255,.18);border-radius:14px;background:rgba(14,15,16,.94);box-shadow:0 14px 46px rgba(0,0,0,.28);backdrop-filter:blur(18px);color:#fff;display:grid;grid-template-columns:1fr auto 1fr;align-items:center;gap:16px;font-family:"IBM Plex Sans ACS",sans-serif;font-size:.82rem;letter-spacing:0;line-height:1.25}
.review-switcher a{color:#fff;text-decoration:none}
.review-switcher__all{display:inline-flex;align-items:center;min-height:44px;font-weight:650}
.review-switcher__current{text-align:center;display:grid;gap:2px}
.review-switcher__current strong{font-size:.82rem;white-space:nowrap}
.review-switcher__eyebrow{text-transform:uppercase;color:#aeb0b3;font-size:.62rem;letter-spacing:.16em}
.review-switcher__list{display:flex;justify-content:flex-end;gap:6px}
.review-switcher__concept{width:40px;height:40px;border-radius:9px;border:1px solid #45474c;display:grid;place-items:center;font-weight:700;transition:background .2s,color .2s,transform .2s}
.review-switcher__concept:hover{background:#303238;transform:translateY(-2px)}
.review-switcher__concept[aria-current="page"]{background:#f6f2e8;border-color:#f6f2e8;color:#101112}

@media(max-width:680px){
  .review-switcher{grid-template-columns:auto 1fr;padding:8px 9px 8px 12px;bottom:10px;min-height:58px}
  .review-switcher__current{display:none}
  .review-switcher__list{justify-content:flex-end}
  .review-switcher__all{font-size:0;width:40px}
  .review-switcher__all span{font-size:1.1rem}
  .review-switcher__concept{width:36px;height:36px}
}

@media(prefers-reduced-motion:reduce){
  html{scroll-behavior:auto}
  *,*::before,*::after{animation-duration:.001ms!important;animation-iteration-count:1!important;transition-duration:.001ms!important;scroll-behavior:auto!important}
}
`

const reviewCSS = `
.review-index{min-height:100vh;background:#f3efe4;color:#171716;padding:clamp(32px,6vw,92px) clamp(20px,5vw,76px);font-family:"IBM Plex Sans ACS",sans-serif}
.review-index__header{max-width:1120px;margin:0 auto 70px;display:grid;grid-template-columns:minmax(0,1.5fr) minmax(260px,.65fr);column-gap:64px;align-items:end}
.review-kicker{grid-column:1/-1;margin:0 0 28px;text-transform:uppercase;letter-spacing:.18em;font-size:.72rem;font-weight:700}
.review-index h1{font-family:"Fraunces ACS",serif;font-weight:520;font-size:clamp(3.2rem,8vw,8.4rem);line-height:.86;letter-spacing:-.055em;margin:0;max-width:880px}
.review-intro{font-size:clamp(1rem,1.5vw,1.3rem);line-height:1.6;margin:0 0 25px}
.review-note{font-size:.82rem;line-height:1.5;border-top:1px solid #171716;padding-top:14px}
.review-grid{max-width:1360px;margin:0 auto;display:grid;grid-template-columns:repeat(12,1fr);gap:24px}
.review-card{grid-column:span 4;min-height:440px;border:1px solid #191919;background:#fff;display:grid;grid-template-rows:190px 1fr;box-shadow:7px 7px 0 #171716;transition:transform .25s,box-shadow .25s}
.review-card:nth-child(4),.review-card:nth-child(5){grid-column:span 6}
.review-card:hover{transform:translate(-3px,-3px);box-shadow:12px 12px 0 #171716}
.review-card__swatch{display:grid;place-items:center;overflow:hidden;position:relative;border-bottom:1px solid #191919}
.review-card__swatch span{font-size:5.5rem;font-weight:800;line-height:1}
.review-card__body{padding:24px;display:flex;flex-direction:column;align-items:flex-start}
.review-card__number{text-transform:uppercase;letter-spacing:.16em;font-size:.68rem;font-weight:700;margin:0 0 12px}
.review-card h2{font-size:clamp(1.55rem,2.2vw,2.15rem);line-height:1;margin:0 0 15px;letter-spacing:-.04em}
.review-card__body>p:not(.review-card__number){font-size:.92rem;line-height:1.55;margin-bottom:24px;max-width:38ch}
.review-card__link{margin-top:auto;display:inline-flex;align-items:center;min-height:44px;font-weight:700;text-decoration:none;border-bottom:2px solid}
.review-card--editorial-workshop .review-card__swatch{background:#efe3cc;color:#d64b2a;font-family:"Fraunces ACS",serif}
.review-card--editorial-workshop .review-card__swatch::after{content:"THE WORK / 2026";position:absolute;right:-22px;top:34px;transform:rotate(90deg);font:600 .58rem "IBM Plex Sans ACS";letter-spacing:.15em;color:#171716}
.review-card--night-signal .review-card__swatch{background:#080d0c;color:#bafa46;font-family:"IBM Plex Mono ACS",monospace;background-image:linear-gradient(rgba(186,250,70,.08) 1px,transparent 1px),linear-gradient(90deg,rgba(186,250,70,.08) 1px,transparent 1px);background-size:22px 22px}
.review-card--swiss-index .review-card__swatch{background:#f5f4ed;color:#e32d20;font-family:"Archivo Black ACS",sans-serif;justify-items:start;padding-left:28px}
.review-card--sticker-desk .review-card__swatch{background:#f8cb45;color:#102e54;font-family:"Bungee ACS",sans-serif;transform-origin:center}
.review-card--sticker-desk .review-card__swatch span{transform:rotate(-8deg);background:#f6f1df;padding:10px 24px;border:3px solid #102e54;border-radius:50%;box-shadow:6px 6px 0 #ef6656}
.review-card--soft-industrial .review-card__swatch{background:#cbd1c3;color:#273029;font-family:"Newsreader ACS",serif;background-image:linear-gradient(90deg,transparent 49.5%,rgba(39,48,41,.16) 50%,transparent 50.5%)}
.review-index__footer{max-width:1360px;margin:76px auto 0;border-top:1px solid;padding-top:18px;display:flex;justify-content:space-between;gap:30px;font-size:.75rem;text-transform:uppercase;letter-spacing:.1em}
.review-not-found{min-height:100vh;padding:12vw 8vw;background:#f3efe4;display:flex;flex-direction:column;align-items:flex-start;justify-content:center}
.review-not-found h1{font:500 clamp(3rem,9vw,8rem)/.92 "Fraunces ACS",serif;max-width:900px;margin:0 0 24px}
.review-not-found p:not(.review-kicker){font-size:1.15rem;max-width:540px;line-height:1.6}
.review-not-found a{font-weight:700;min-height:44px;display:flex;align-items:center}
@media(max-width:900px){.review-index__header{grid-template-columns:1fr;row-gap:30px}.review-card,.review-card:nth-child(4),.review-card:nth-child(5){grid-column:span 6}}
@media(max-width:600px){.review-index{padding:30px 16px 70px}.review-index__header{margin-bottom:46px}.review-index h1{font-size:3.8rem}.review-card,.review-card:nth-child(4),.review-card:nth-child(5){grid-column:1/-1;min-height:400px}.review-index__footer{display:block}.review-index__footer p{margin-bottom:9px}}
`
