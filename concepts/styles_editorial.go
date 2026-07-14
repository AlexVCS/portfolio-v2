package concepts

const editorialCSS = `
.concept--editorial{--ed-paper:#eee4d1;--ed-ink:#1d1b19;--ed-red:#d94a2d;--ed-blue:#194a8d;background:var(--ed-paper);color:var(--ed-ink);font-family:"IBM Plex Sans ACS",sans-serif;padding-bottom:90px}
.ed-nav{height:82px;border-bottom:1px solid var(--ed-ink);padding:0 clamp(20px,4vw,70px);display:grid;grid-template-columns:1fr auto 1fr;align-items:center;text-transform:uppercase;font-size:.7rem;letter-spacing:.15em}
.ed-nav p{margin:0;text-align:center}
.ed-nav nav{justify-self:end;display:flex;gap:24px}
.ed-nav a{text-decoration:none;min-height:44px;display:flex;align-items:center}
.ed-mark{font:700 1rem "Fraunces ACS",serif;letter-spacing:-.03em}
.ed-hero{position:relative;max-width:1450px;margin:auto;min-height:calc(100vh - 82px);padding:clamp(30px,6vw,92px) clamp(20px,5vw,80px) 70px;display:grid;grid-template-columns:1.15fr .72fr .76fr;grid-template-rows:auto 1fr auto;gap:22px 38px}
.ed-hero__edition{grid-column:1/-1;display:flex;justify-content:space-between;border-top:1px solid;padding-top:8px;text-transform:uppercase;font-size:.64rem;letter-spacing:.16em}
.ed-hero__headline{grid-column:1/3;grid-row:2;z-index:2;align-self:start;padding-top:2vw}
.ed-hello{color:var(--ed-red);font:italic 480 clamp(3rem,7vw,7.8rem)/.82 "Fraunces ACS",serif;letter-spacing:-.06em;margin-bottom:.12em!important}
.ed-hero h1{font:520 clamp(4.2rem,9vw,10.5rem)/.75 "Fraunces ACS",serif;letter-spacing:-.075em;max-width:9.3ch;margin:0}
.ed-portrait{grid-column:2/3;grid-row:2/4;align-self:end;margin:70px 0 0;position:relative;transform:rotate(1.5deg);z-index:1}
.ed-portrait::before{content:"";position:absolute;inset:-12px 10px 18px -13px;border:1px solid var(--ed-blue);z-index:-1}
.ed-portrait img{width:100%;height:min(63vh,720px);object-fit:cover;object-position:center 20%;filter:saturate(.76) contrast(1.03)}
.ed-portrait figcaption{font-size:.58rem;text-transform:uppercase;letter-spacing:.12em;margin-top:10px;display:flex;justify-content:space-between}
.ed-hero__intro{grid-column:3;grid-row:2;align-self:end;border-top:5px solid var(--ed-ink);padding-top:18px;font-size:clamp(1rem,1.35vw,1.25rem);line-height:1.55}
.ed-dropcap{float:left;color:var(--ed-red);font:600 5.2rem/.7 "Fraunces ACS",serif;margin:.18em .1em 0 0}
.ed-socials{margin-top:28px;border-top:1px solid;padding-top:12px}
.ed-socials .social-link{font-size:.68rem;text-transform:uppercase;letter-spacing:.1em}
.ed-socials .social-short{display:none}
.ed-margin-note{position:absolute;right:clamp(20px,5vw,80px);bottom:70px;width:19ch;font:italic 400 .8rem/1.4 "Fraunces ACS",serif;transform:rotate(-3deg);color:var(--ed-blue)}
.ed-work{background:#f7f1e7;padding:clamp(70px,10vw,160px) clamp(20px,6vw,100px)}
.ed-section-heading{display:grid;grid-template-columns:1fr 2fr;align-items:end;max-width:1320px;margin:0 auto clamp(60px,8vw,120px);border-bottom:1px solid;padding-bottom:24px}
.ed-section-heading p{font-size:.68rem;text-transform:uppercase;letter-spacing:.16em;margin:0}
.ed-section-heading h2{font:500 clamp(2.7rem,5.8vw,6.2rem)/.93 "Fraunces ACS",serif;letter-spacing:-.045em;margin:0;max-width:10ch}
.ed-project{max-width:1320px;margin:0 auto clamp(100px,14vw,210px);display:grid;grid-template-columns:.25fr 1.1fr .7fr;gap:24px 42px;align-items:start}
.ed-project:nth-of-type(even){grid-template-columns:.25fr .7fr 1.1fr}
.ed-project:nth-of-type(even) .ed-project__image{grid-column:3}
.ed-project:nth-of-type(even) .ed-project__copy{grid-column:2;grid-row:1}
.ed-project__meta{font-size:.62rem;text-transform:uppercase;letter-spacing:.14em;display:grid;gap:12px}
.ed-project__meta span:first-child{font:500 3rem/1 "Fraunces ACS",serif;color:var(--ed-red)}
.ed-project__image{height:min(70vw,760px);overflow:hidden;border:1px solid var(--ed-ink);background:#d8d4cb;box-shadow:15px 15px 0 var(--ed-blue)}
.ed-project__image img{width:100%;height:100%;object-fit:cover;object-position:top;transition:transform .7s cubic-bezier(.2,.8,.2,1)}
.ed-project__image:hover img{transform:scale(1.025)}
.ed-project__copy{padding-top:22px;border-top:5px solid}
.ed-project__eyebrow{font-size:.64rem;text-transform:uppercase;letter-spacing:.14em;color:var(--ed-red)}
.ed-project h3{font:520 clamp(2.2rem,4vw,4.8rem)/.94 "Fraunces ACS",serif;letter-spacing:-.045em;margin-bottom:30px}
.ed-project__tech{gap:0!important;border-top:1px solid}
.ed-project__tech li{width:50%;border-bottom:1px solid;padding:10px 0;font-size:.74rem;text-transform:uppercase;letter-spacing:.08em}
.ed-project__actions{margin-top:34px}
.ed-project .project-link{border:1px solid;padding:0 16px;text-decoration:none;font-size:.72rem;text-transform:uppercase;letter-spacing:.1em;transition:background .2s,color .2s}
.ed-project .project-link:hover{background:var(--ed-ink);color:var(--ed-paper)}
.ed-contact{padding:clamp(90px,12vw,180px) clamp(20px,8vw,130px);background:var(--ed-red);color:#fff;position:relative}
.ed-contact>p{text-transform:uppercase;letter-spacing:.16em;font-size:.68rem}
.ed-contact h2{font:500 clamp(3.2rem,8vw,9rem)/.86 "Fraunces ACS",serif;letter-spacing:-.06em;max-width:10ch}
.ed-email{margin-top:50px}
.ed-email .email-value{font:500 clamp(1.05rem,2.2vw,2.4rem) "Fraunces ACS",serif;border-bottom:1px solid}
.ed-email .ui-copy-btn{border:1px solid #fff;background:transparent;color:#fff;border-radius:0;padding:0 18px;text-transform:uppercase;font-size:.7rem;letter-spacing:.12em}
.ed-footer{display:flex;justify-content:space-between;align-items:center;padding:28px clamp(20px,5vw,80px);font-size:.68rem;text-transform:uppercase;letter-spacing:.1em}
.ed-footer p{margin:0}
@media(max-width:980px){
  .ed-hero{grid-template-columns:1.1fr .8fr;grid-template-rows:auto auto auto}
  .ed-hero__headline{grid-column:1/-1}
  .ed-portrait{grid-column:1;grid-row:3;margin-top:30px}
  .ed-hero__intro{grid-column:2;grid-row:3;align-self:center}
  .ed-margin-note{display:none}
  .ed-project,.ed-project:nth-of-type(even){grid-template-columns:.18fr 1fr;gap:25px}
  .ed-project__image,.ed-project:nth-of-type(even) .ed-project__image{grid-column:2;grid-row:1;height:750px}
  .ed-project__copy,.ed-project:nth-of-type(even) .ed-project__copy{grid-column:2;grid-row:2}
}
@media(max-width:650px){
  .ed-nav{height:68px;grid-template-columns:1fr auto}.ed-nav p{display:none}.ed-nav nav{gap:14px}
  .ed-hero{display:block;min-height:0;padding-bottom:90px}.ed-hero__edition{margin-bottom:52px}.ed-hero h1{font-size:4.4rem;line-height:.82}.ed-hello{font-size:3.4rem}
  .ed-portrait{width:78%;margin:52px 0 42px auto}.ed-portrait img{height:470px}.ed-hero__intro{font-size:1rem}.ed-section-heading{grid-template-columns:1fr;gap:22px}.ed-section-heading h2{font-size:3.4rem}
  .ed-project,.ed-project:nth-of-type(even){display:block}.ed-project__meta{display:flex;justify-content:space-between;align-items:end;margin-bottom:14px}.ed-project__image,.ed-project:nth-of-type(even) .ed-project__image{display:block;height:620px;box-shadow:8px 8px 0 var(--ed-blue)}.ed-project__copy{margin-top:32px}.ed-project h3{font-size:2.7rem}
  .ed-contact h2{font-size:4rem}.ed-email .email-value{font-size:1rem}.ed-footer{display:block;padding-bottom:100px}.ed-footer p{margin-bottom:14px}
}
`
