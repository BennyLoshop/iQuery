import{U as K,V as M,d as A,W as k,a as _,b as B,f as R,u as g,h as C,j as T,v as I,k as z,n as $,X as V,Y as W,D as X,Z as Y,l as E,$ as q,C as D,s as m,r as w,p as J,c as Q,I as U,J as f,K as y,x as v,t as S,P as Z,Q as G,a0 as H,a1 as P,N as ee}from"./index-Csy7bWF2.js";import{D as oe}from"./Dropdown-C4LFUmzh.js";import{u as re}from"./composables-CGjPIzM7.js";import{u as te}from"./use-message-CDy5eO4N.js";import"./create-DsPadHy7.js";import"./format-length-4n2UTPcY.js";function le(s){const{baseColor:e,textColor2:t,bodyColor:l,cardColor:n,dividerColor:o,actionColor:i,scrollbarColor:a,scrollbarColorHover:r,invertedColor:c}=s;return{textColor:t,textColorInverted:"#FFF",color:l,colorEmbedded:i,headerColor:n,headerColorInverted:c,footerColor:i,footerColorInverted:c,headerBorderColor:o,headerBorderColorInverted:c,footerBorderColor:o,footerBorderColorInverted:c,siderBorderColor:o,siderBorderColorInverted:c,siderColor:n,siderColorInverted:c,siderToggleButtonBorder:`1px solid ${o}`,siderToggleButtonColor:e,siderToggleButtonIconColor:t,siderToggleButtonIconColorInverted:t,siderToggleBarColor:k(l,a),siderToggleBarColorHover:k(l,r),__invertScrollbar:"true"}}const N=K({name:"Layout",common:A,peers:{Scrollbar:M},self:le}),O={type:String,default:"static"};var se=_("layout",`
 color: var(--n-text-color);
 background-color: var(--n-color);
 box-sizing: border-box;
 position: relative;
 z-index: auto;
 flex: auto;
 overflow: hidden;
 transition:
 box-shadow .3s var(--n-bezier),
 background-color .3s var(--n-bezier),
 color .3s var(--n-bezier);
`,[_("layout-scroll-container",`
 overflow-x: hidden;
 box-sizing: border-box;
 height: 100%;
 `),B("absolute-positioned",`
 position: absolute;
 left: 0;
 right: 0;
 top: 0;
 bottom: 0;
 `)]);const ae={embedded:Boolean,position:O,nativeScrollbar:{type:Boolean,default:!0},scrollbarProps:Object,onScroll:Function,contentClass:String,contentStyle:{type:[String,Object],default:""},hasSider:Boolean,siderPlacement:{type:String,default:"left"}},ne=Q("n-layout");function j(s){return R({name:s?"LayoutContent":"Layout",props:{...g.props,...ae},setup(e){const t=w(null),l=w(null),{mergedClsPrefixRef:n,inlineThemeDisabled:o}=E(e),i=g("Layout","-layout",se,N,e,n);function a(d,u){if(e.nativeScrollbar){const{value:h}=t;h&&(u===void 0?h.scrollTo(d):h.scrollTo(d,u))}else{const{value:h}=l;h&&h.scrollTo(d,u)}}J(ne,e);let r=0,c=0;const p=d=>{var h;const u=d.target;r=u.scrollLeft,c=u.scrollTop,(h=e.onScroll)==null||h.call(e,d)};q(()=>{if(e.nativeScrollbar){const d=t.value;d&&(d.scrollTop=c,d.scrollLeft=r)}});const x={display:"flex",flexWrap:"nowrap",width:"100%",flexDirection:"row"},F={scrollTo:a},L=m(()=>{const{common:{cubicBezierEaseInOut:d},self:u}=i.value;return{"--n-bezier":d,"--n-color":e.embedded?u.colorEmbedded:u.color,"--n-text-color":u.textColor}}),b=o?D("layout",m(()=>e.embedded?"e":""),L,e):void 0;return{mergedClsPrefix:n,scrollableElRef:t,scrollbarInstRef:l,hasSiderStyle:x,mergedTheme:i,handleNativeElScroll:p,cssVars:o?void 0:L,themeClass:b==null?void 0:b.themeClass,onRender:b==null?void 0:b.onRender,...F}},render(){var o;const{mergedClsPrefix:e,hasSider:t}=this;(o=this.onRender)==null||o.call(this);const l=t?this.hasSiderStyle:void 0,n=[this.themeClass,s&&`${e}-layout-content`,`${e}-layout`,`${e}-layout--${this.position}-positioned`];return C(),T("div",{class:z(n),style:I(this.cssVars)},[this.nativeScrollbar?(C(),T("div",{key:0,ref:"scrollableElRef",class:z([`${e}-layout-scroll-container`,this.contentClass]),style:I([this.contentStyle,l]),onScroll:this.handleNativeElScroll},[$(()=>{var i,a;return(a=(i=this.$slots).default)==null?void 0:a.call(i)})],46,["onScroll"])):(C(),V(Y,X({key:1},this.scrollbarProps,{onScroll:this.onScroll,ref:"scrollbarInstRef",theme:this.mergedTheme.peers.Scrollbar,themeOverrides:this.mergedTheme.peerOverrides.Scrollbar,contentClass:this.contentClass,contentStyle:[this.contentStyle,l]}),W(this.$slots),1040,["onScroll","theme","themeOverrides","contentClass","contentStyle"]))],6)}})}var ie=j(!1),ce=j(!0),de=_("layout-header",`
 transition:
 color .3s var(--n-bezier),
 background-color .3s var(--n-bezier),
 box-shadow .3s var(--n-bezier),
 border-color .3s var(--n-bezier);
 box-sizing: border-box;
 width: 100%;
 background-color: var(--n-color);
 color: var(--n-text-color);
`,[B("absolute-positioned",`
 position: absolute;
 left: 0;
 right: 0;
 top: 0;
 `),B("bordered",`
 border-bottom: solid 1px var(--n-border-color);
 `)]);const ue={position:O,inverted:Boolean,bordered:Boolean};var he=R({name:"LayoutHeader",props:{...g.props,...ue},setup(s){const{mergedClsPrefixRef:e,inlineThemeDisabled:t}=E(s),l=g("Layout","-layout-header",de,N,s,e),n=m(()=>{const{common:{cubicBezierEaseInOut:i},self:a}=l.value,r={"--n-bezier":i};return s.inverted?(r["--n-color"]=a.headerColorInverted,r["--n-text-color"]=a.textColorInverted,r["--n-border-color"]=a.headerBorderColorInverted):(r["--n-color"]=a.headerColor,r["--n-text-color"]=a.textColor,r["--n-border-color"]=a.headerBorderColor),r}),o=t?D("layout-header",m(()=>s.inverted?"a":"b"),n,s):void 0;return{mergedClsPrefix:e,cssVars:t?void 0:n,themeClass:o==null?void 0:o.themeClass,onRender:o==null?void 0:o.onRender}},render(){var e;const{mergedClsPrefix:s}=this;return(e=this.onRender)==null||e.call(this),C(),T("div",{class:z([`${s}-layout-header`,this.themeClass,this.position&&`${s}-layout-header--${this.position}-positioned`,this.bordered&&`${s}-layout-header--bordered`]),style:I(this.cssVars)},[$(()=>{var t,l;return(l=(t=this.$slots).default)==null?void 0:l.call(t)})],6)}});const be={class:"admin-header-inner"},fe={class:"page-container"},xe=R({__name:"AdminLayout",setup(s){const e=U(),t=ee(),l=re(),n=te(),o=m(()=>[{key:"logout",label:"退出登录"}]);function i(r){r==="logout"&&l.warning({title:"退出登录",content:"确定要退出当前管理端账号吗？",positiveText:"退出登录",negativeText:"取消",onPositiveClick:async()=>{await e.logout(),n.success("已退出登录"),await t.replace({name:"login"})}})}const a=m(()=>{var r;return((r=e.user)==null?void 0:r.username)||"管理员"});return(r,c)=>{const p=P("router-link"),x=P("router-view");return C(),V(y(ie),{class:"admin-shell"},{default:f(()=>[v(y(he),{bordered:"",class:"admin-header"},{default:f(()=>[S("div",be,[v(p,{to:"/admin",class:"brand","aria-label":"中育新问卷首页"},{default:f(()=>[...c[0]||(c[0]=[S("span",null,"中育新问卷",-1)])]),_:1}),v(y(oe),{options:o.value,trigger:"click",onSelect:i},{default:f(()=>[v(y(Z),{quaternary:""},{default:f(()=>[G(H(a.value),1)]),_:1})]),_:1},8,["options"])])]),_:1}),v(y(ce),{class:"admin-content","content-style":"padding: 26px 16px 56px;"},{default:f(()=>[S("div",fe,[v(x)])]),_:1})]),_:1})}}});export{xe as default};
