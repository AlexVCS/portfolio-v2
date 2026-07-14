package concepts

const nightCSS = `
.concept--night{--ns-bg:#070c0b;--ns-panel:#0e1715;--ns-grid:rgba(126,255,190,.09);--ns-green:#b9ff4d;--ns-cyan:#70f5e0;--ns-text:#e8f2ed;--ns-muted:#8da09a;background:var(--ns-bg);color:var(--ns-text);font-family:"IBM Plex Mono ACS",monospace;padding-bottom:100px;background-image:linear-gradient(var(--ns-grid) 1px,transparent 1px),linear-gradient(90deg,var(--ns-grid) 1px,transparent 1px);background-size:48px 48px}
.concept--night::before{content:"";position:fixed;inset:0;pointer-events:none;z-index:2;background:radial-gradient(circle at 65% 18%,rgba(112,245,224,.09),transparent 30%),linear-gradient(rgba(255,255,255,.015) 50%,transparent 50%);background-size:auto,100% 4px;mix-blend-mode:screen}
.ns-header{position:relative;z-index:3;height:76px;padding:0 clamp(18px,4vw,66px);border-bottom:1px solid #294139;background:rgba(7,12,11,.88);display:grid;grid-template-columns:1fr auto 1fr;align-items:center;font-size:.66rem;letter-spacing:.08em}
.ns-header p{margin:0;color:var(--ns-green);font-size:.58rem}
.ns-logo{display:flex;gap:9px;align-items:center;text-decoration:none;min-height:44px}.ns-logo span{color:var(--ns-green);animation:nsPulse 1.8s infinite}
.ns-header nav{justify-self:end;display:flex;gap:20px}.ns-header nav a{min-height:44px;display:flex;align-items:center;text-decoration:none;color:var(--ns-cyan)}
.ns-hero{position:relative;z-index:3;max-width:1440px;min-height:calc(100vh - 76px);margin:auto;padding:clamp(55px,8vw,120px) clamp(18px,5vw,76px);display:grid;grid-template-columns:1.2fr .72fr;gap:8vw;align-items:center}
.ns-hero__copy{position:relative}
.ns-kicker,.ns-section-head p,.ns-contact>div>p{color:var(--ns-green);font-size:.66rem;letter-spacing:.14em;margin-bottom:25px!important}
.ns-hero h1{font:700 clamp(3.5rem,7.3vw,8.1rem)/.84 "Syne ACS",sans-serif;letter-spacing:-.07em;margin:0 0 36px;text-transform:uppercase;max-width:9ch;text-shadow:0 0 35px rgba(112,245,224,.1)}
.ns-hero h1 span{display:block;color:transparent;-webkit-text-stroke:1.5px var(--ns-cyan);font-size:.57em;letter-spacing:.02em;margin-bottom:.2em}
.ns-intro{max-width:680px;color:#b5c5c0;line-height:1.7;font-size:clamp(.9rem,1.2vw,1.08rem);border-left:2px solid var(--ns-green);padding-left:20px}
.ns-command-row{margin-top:42px;display:flex;flex-wrap:wrap;gap:22px;align-items:center}
.ns-primary{min-height:50px;padding:0 20px;background:var(--ns-green);color:#07100b;text-decoration:none;display:flex;align-items:center;font-weight:700;font-size:.72rem;box-shadow:5px 5px 0 var(--ns-cyan);transition:transform .2s,box-shadow .2s}
.ns-primary:hover{transform:translate(3px,3px);box-shadow:2px 2px 0 var(--ns-cyan)}
.ns-socials .social-label{display:none}.ns-socials .social-short{width:44px;height:44px;border:1px solid #315148;color:var(--ns-cyan);font-size:.68rem;transition:border-color .2s,background .2s}.ns-socials .social-link:hover .social-short{background:rgba(112,245,224,.1);border-color:var(--ns-cyan)}
.ns-portrait-panel{position:relative;background:#101a18;border:1px solid #315148;padding:17px;box-shadow:24px 24px 0 rgba(185,255,77,.06)}
.ns-portrait-panel::before,.ns-portrait-panel::after{content:"";position:absolute;width:28px;height:28px;border-color:var(--ns-green)}
.ns-portrait-panel::before{left:-7px;top:-7px;border-left:2px solid;border-top:2px solid}.ns-portrait-panel::after{right:-7px;bottom:-7px;border-right:2px solid;border-bottom:2px solid}
.ns-portrait-panel__labels{display:flex;justify-content:space-between;margin-bottom:12px;font-size:.55rem;color:var(--ns-cyan)}
.ns-portrait-panel img{width:100%;height:min(65vh,650px);object-fit:cover;object-position:center 20%;filter:grayscale(.6) sepia(.18) hue-rotate(95deg) contrast(1.12)}
.ns-scanline{position:absolute;left:17px;right:17px;top:35%;height:2px;background:var(--ns-green);box-shadow:0 0 18px var(--ns-green);opacity:.5;animation:nsScan 5s ease-in-out infinite}
.ns-work{position:relative;z-index:3;padding:clamp(90px,12vw,170px) clamp(18px,5vw,76px);border-top:1px solid #294139;background:rgba(7,12,11,.92)}
.ns-section-head{max-width:1350px;margin:0 auto 60px;display:flex;align-items:end;justify-content:space-between;gap:40px;border-bottom:1px solid #315148;padding-bottom:26px}
.ns-section-head p{margin-bottom:0!important}.ns-section-head h2{font:700 clamp(2.5rem,5vw,5.5rem)/.9 "Syne ACS",sans-serif;letter-spacing:-.06em;text-transform:uppercase;margin:0}
.ns-project-grid{max-width:1350px;margin:auto;display:grid;grid-template-columns:repeat(3,1fr);gap:22px}
.ns-project{border:1px solid #294139;background:var(--ns-panel);padding:13px;transition:border-color .3s,transform .3s;min-width:0}
.ns-project:hover{border-color:var(--ns-cyan);transform:translateY(-6px)}
.ns-project__topline{display:flex;justify-content:space-between;padding:5px 3px 13px;color:var(--ns-muted);font-size:.55rem;letter-spacing:.1em}
.ns-live-dot{color:var(--ns-green)}.ns-live-dot::before{content:"";display:inline-block;width:6px;height:6px;border-radius:50%;background:var(--ns-green);margin-right:7px;box-shadow:0 0 9px var(--ns-green)}
.ns-project__screen{position:relative;height:560px;overflow:hidden;border:1px solid #21332e;background:#070b0a;padding-top:31px}
.ns-screen-chrome{position:absolute;inset:0 0 auto;height:31px;border-bottom:1px solid #21332e;display:flex;align-items:center;gap:5px;padding-left:10px}.ns-screen-chrome span{width:6px;height:6px;border-radius:50%;background:#46665c}.ns-screen-chrome span:first-child{background:var(--ns-green)}
.ns-project__screen img{width:100%;height:100%;object-fit:cover;object-position:top;filter:saturate(.82) contrast(1.05)}
.ns-project__info{padding:24px 5px 8px}.ns-project h3{font:650 clamp(1.4rem,2vw,2rem)/1 "Syne ACS",sans-serif;text-transform:uppercase;letter-spacing:-.035em;margin-bottom:20px}
.ns-project__tech{gap:6px}.ns-project__tech li{border:1px solid #294139;padding:6px 8px;color:var(--ns-muted);font-size:.58rem}
.ns-project__actions{margin-top:24px}.ns-project .project-link{font-size:.62rem;text-decoration:none;color:var(--ns-cyan);border-bottom:1px solid #315148}
.ns-contact{position:relative;z-index:3;margin:0 clamp(18px,5vw,76px);padding:clamp(65px,8vw,100px);border:1px solid #315148;background:#0d1513;display:flex;justify-content:space-between;align-items:end;gap:50px}
.ns-contact h2{font:700 clamp(2.8rem,6vw,6rem)/.9 "Syne ACS",sans-serif;text-transform:uppercase;margin:0}
.ns-email{justify-content:flex-end}.ns-email .email-value{color:var(--ns-cyan);font-size:clamp(.82rem,1.5vw,1.1rem)}.ns-email .ui-copy-btn{background:var(--ns-green);border:0;color:#07100b;padding:0 18px;border-radius:0;font:700 .65rem "IBM Plex Mono ACS",monospace}
.ns-footer{position:relative;z-index:3;padding:28px clamp(18px,5vw,76px) 110px;display:flex;justify-content:space-between;color:var(--ns-muted);font-size:.6rem;letter-spacing:.08em}.ns-footer p{margin:0}.ns-footer .resume-link{color:var(--ns-cyan)}
@keyframes nsPulse{50%{opacity:.35;text-shadow:0 0 10px var(--ns-green)}}
@keyframes nsScan{0%,100%{top:22%}50%{top:82%}}
@media(max-width:1000px){.ns-hero{grid-template-columns:1fr .65fr;gap:5vw}.ns-project-grid{grid-template-columns:1fr}.ns-project{display:grid;grid-template-columns:.8fr 1fr}.ns-project__topline{grid-column:1/-1}.ns-project__screen{height:540px}.ns-project__info{padding:40px}.ns-contact{display:block}.ns-email{justify-content:flex-start;margin-top:40px}}
@media(max-width:680px){.ns-header{height:66px;grid-template-columns:1fr auto}.ns-header p{display:none}.ns-header nav{gap:10px}.ns-header nav a{font-size:.58rem}.ns-hero{display:flex;flex-direction:column;padding-top:60px}.ns-hero h1{font-size:4rem}.ns-portrait-panel{width:85%;align-self:flex-end}.ns-portrait-panel img{height:480px}.ns-section-head{display:block}.ns-section-head h2{font-size:3.2rem}.ns-project{display:block}.ns-project__screen{height:600px}.ns-project__info{padding:28px 6px 10px}.ns-contact{padding:48px 22px}.ns-contact h2{font-size:3.4rem}.ns-email{display:block}.ns-email .email-value{display:block;margin-bottom:18px}.ns-footer{display:block;padding-bottom:110px}.ns-footer p{margin-bottom:12px}}
`
