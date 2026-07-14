package concepts

const swissCSS = `
.concept--swiss{--sw-bg:#f3f2eb;--sw-black:#111;--sw-red:#e12c20;background:var(--sw-bg);color:var(--sw-black);font-family:"Archivo ACS",sans-serif;padding-bottom:90px}
.sw-header{height:74px;border-bottom:2px solid;padding:0 clamp(16px,3vw,48px);display:grid;grid-template-columns:2fr 1fr 1fr;align-items:center;font-size:.72rem;font-weight:700;letter-spacing:-.01em}
.sw-header p{margin:0}.sw-header nav{display:flex;justify-content:space-between;gap:16px}.sw-header a{text-decoration:none;display:flex;align-items:center;min-height:44px}.sw-name{font-family:"Archivo Black ACS",sans-serif}
.sw-hero{display:grid;grid-template-columns:repeat(12,1fr);grid-template-rows:auto auto;min-height:calc(100vh - 74px);border-bottom:2px solid;padding:clamp(22px,3vw,48px);gap:20px}
.sw-hero__index{grid-column:1/3;font-size:.7rem;font-weight:800;margin:0}
.sw-hero h1{grid-column:1/10;grid-row:2;font:400 clamp(4.1rem,10.5vw,11.5rem)/.77 "Archivo Black ACS",sans-serif;letter-spacing:-.073em;margin:0;z-index:2;align-self:end}
.sw-hero h1 span{color:var(--sw-red);display:block}
.sw-hero__portrait{grid-column:9/13;grid-row:1/3;overflow:hidden;align-self:stretch;min-height:590px;border-left:2px solid}
.sw-hero__portrait img{width:100%;height:100%;object-fit:cover;object-position:47% 20%;filter:grayscale(1) contrast(1.17)}
.sw-hero__intro{grid-column:4/8;grid-row:1;align-self:start;font-size:clamp(.9rem,1.25vw,1.1rem);line-height:1.45;margin:0;padding-top:1px}
.sw-hero__links{grid-column:8/9;grid-row:1;display:flex;flex-direction:column;gap:18px;align-items:flex-start}
.sw-socials{display:grid!important;gap:1px!important}.sw-socials .social-link{min-height:24px;font-size:.65rem;font-weight:800;text-decoration:none}.sw-socials .social-short{display:none}.sw-resume{font-size:.65rem;font-weight:800;text-decoration:none;border-bottom:2px solid;min-height:30px;display:flex;align-items:center}
.sw-work{padding:clamp(70px,8vw,130px) clamp(16px,3vw,48px)}
.sw-section-head{display:grid;grid-template-columns:2fr 5fr 5fr;border-top:4px solid;padding-top:14px;margin-bottom:70px}
.sw-section-head p{font-size:.65rem;font-weight:800}.sw-section-head h2{grid-column:2/-1;font:400 clamp(3.5rem,8vw,8.8rem)/.78 "Archivo Black ACS",sans-serif;letter-spacing:-.065em;margin:0}
.sw-projects{display:grid;grid-template-columns:repeat(12,1fr);border-top:2px solid}
.sw-project{grid-column:1/-1;display:grid;grid-template-columns:2fr 4fr 4fr 2fr;gap:20px;align-items:start;padding:26px 0 60px;border-bottom:2px solid}
.sw-project__number{font:400 clamp(3rem,6vw,6rem)/.8 "Archivo Black ACS",sans-serif;color:var(--sw-red);margin:0}
.sw-project h3{font:400 clamp(2.4rem,5vw,5.4rem)/.88 "Archivo Black ACS",sans-serif;letter-spacing:-.055em;margin:0;max-width:8ch}
.sw-project__visual{height:520px;overflow:hidden;border:2px solid;background:#ddd}.sw-project__visual img{width:100%;height:100%;object-fit:cover;object-position:top;filter:saturate(.75)}
.sw-project__tech{display:block!important}.sw-project__tech li{border-top:1px solid;padding:8px 0;font-size:.65rem;font-weight:700}.sw-project__tech li:last-child{border-bottom:1px solid}
.sw-project__actions{grid-column:2/3;align-self:end;margin-top:-80px}.sw-project .project-link{background:var(--sw-black);color:#fff;padding:0 16px;text-decoration:none;font-size:.7rem;font-weight:700}.sw-project .project-link:hover{background:var(--sw-red)}
.sw-contact{padding:clamp(70px,8vw,130px) clamp(16px,3vw,48px) 150px;background:var(--sw-red);color:#fff;display:grid;grid-template-columns:2fr 8fr 2fr;gap:20px}.sw-contact>p{font-size:.65rem;font-weight:800}.sw-contact h2{grid-column:2/-1;font:400 clamp(4rem,9vw,10rem)/.78 "Archivo Black ACS",sans-serif;letter-spacing:-.07em;margin:0;max-width:10ch}.sw-email{grid-column:2/-1;margin-top:60px}.sw-email .email-value{font-size:clamp(1rem,2.2vw,2rem);font-weight:800;border-bottom:3px solid}.sw-email .ui-copy-btn{border:2px solid #fff;color:#fff;background:transparent;border-radius:0;padding:0 18px;font-weight:800}.sw-email .ui-copy-btn:hover{background:#fff;color:var(--sw-red)}
.sw-footer{height:90px;padding:0 clamp(16px,3vw,48px);display:flex;align-items:center;justify-content:space-between;font-size:.6rem;font-weight:800;border-top:2px solid}.sw-footer p{margin:0}
@media(max-width:950px){.sw-hero h1{grid-column:1/11}.sw-hero__portrait{grid-column:9/13}.sw-hero__intro{grid-column:4/8}.sw-project{grid-template-columns:1fr 2fr 2fr}.sw-project__tech{grid-column:2}.sw-project__actions{grid-column:2;margin-top:0}}
@media(max-width:680px){.sw-header{height:66px;grid-template-columns:1fr auto}.sw-header p{display:none}.sw-header nav{gap:14px;font-size:.62rem}.sw-hero{display:grid;grid-template-columns:repeat(6,1fr);min-height:0}.sw-hero__index{grid-column:1/3}.sw-hero h1{grid-column:1/-1;grid-row:2;font-size:4.3rem;line-height:.8}.sw-hero__portrait{grid-column:3/-1;grid-row:3;min-height:520px;border-left:0;margin-top:20px}.sw-hero__intro{grid-column:1/-1;grid-row:4;padding:20px 0;border-top:2px solid}.sw-hero__links{grid-column:1/-1;grid-row:5;flex-direction:row;justify-content:space-between}.sw-socials{display:flex!important}.sw-socials .social-label{display:none}.sw-socials .social-short{display:grid;width:38px;height:38px;border:1px solid}.sw-section-head{display:block}.sw-section-head h2{font-size:4.1rem}.sw-project{display:grid;grid-template-columns:1fr 3fr;padding-bottom:50px}.sw-project__number{grid-column:1}.sw-project h3{grid-column:2;font-size:2.7rem}.sw-project__visual{grid-column:1/-1;height:610px}.sw-project__tech{grid-column:1/-1;display:flex!important;gap:6px;margin-top:15px}.sw-project__tech li{border:1px solid!important;padding:6px}.sw-project__actions{grid-column:1/-1}.sw-contact{display:block}.sw-contact h2{font-size:4.6rem}.sw-email{display:block}.sw-email .email-value{display:block;margin-bottom:20px}.sw-footer{padding-bottom:80px;height:150px}}
`
