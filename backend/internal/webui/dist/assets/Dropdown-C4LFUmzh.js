import{bj as Fe,bk as Le,o as Me,bl as Oe,R as He,aD as ee,w as he,bc as oe,f as A,aj as We,t as q,U as je,d as ge,ah as Ee,a as I,b as N,e as F,u as re,E as xe,a4 as Z,D as X,l as Se,C as ke,s as b,c as ve,h as c,j as g,k as z,r as j,X as S,n as C,aZ as te,F as L,an as Ce,T as Ve,i as E,bm as Pe,aB as ne,p as G,bn as Ue,bo as qe,bp as Ge,al as Xe,am as ye,q as T,b8 as Ze,av as pe,A as $,G as W}from"./index-Csy7bWF2.js";import{p as Je,a as Qe,V as Ye,B as eo,h as be,r as oo,f as Re,P as no,e as to}from"./create-DsPadHy7.js";import{f as ro,u as io}from"./format-length-4n2UTPcY.js";function ao(e={},o){const r=He({ctrl:!1,command:!1,win:!1,shift:!1,tab:!1}),{keydown:n,keyup:t}=e,i=d=>{switch(d.key){case"Control":r.ctrl=!0;break;case"Meta":r.command=!0,r.win=!0;break;case"Shift":r.shift=!0;break;case"Tab":r.tab=!0;break}n!==void 0&&Object.keys(n).forEach(h=>{if(h!==d.key)return;const v=n[h];if(typeof v=="function")v(d);else{const{stop:k=!1,prevent:w=!1}=v;k&&d.stopPropagation(),w&&d.preventDefault(),v.handler(d)}})},l=d=>{switch(d.key){case"Control":r.ctrl=!1;break;case"Meta":r.command=!1,r.win=!1;break;case"Shift":r.shift=!1;break;case"Tab":r.tab=!1;break}t!==void 0&&Object.keys(t).forEach(h=>{if(h!==d.key)return;const v=t[h];if(typeof v=="function")v(d);else{const{stop:k=!1,prevent:w=!1}=v;k&&d.stopPropagation(),w&&d.preventDefault(),v.handler(d)}})},s=()=>{(o===void 0||o.value)&&(ee("keydown",document,i),ee("keyup",document,l)),o!==void 0&&he(o,d=>{d?(ee("keydown",document,i),ee("keyup",document,l)):(oe("keydown",document,i),oe("keyup",document,l))})};return Fe()?(Le(s),Me(()=>{(o===void 0||o.value)&&(oe("keydown",document,i),oe("keyup",document,l))})):s(),Oe(r)}var lo=A({name:"ChevronRight",render(){return(()=>{const e=We("6ab04425f4fcb756");return e[0]||(e[0]=q("svg",{viewBox:"0 0 16 16",fill:"none",xmlns:"http://www.w3.org/2000/svg"},[q("path",{d:"M5.64645 3.14645C5.45118 3.34171 5.45118 3.65829 5.64645 3.85355L9.79289 8L5.64645 12.1464C5.45118 12.3417 5.45118 12.6583 5.64645 12.8536C5.84171 13.0488 6.15829 13.0488 6.35355 12.8536L10.8536 8.35355C11.0488 8.15829 11.0488 7.84171 10.8536 7.64645L6.35355 3.14645C6.15829 2.95118 5.84171 2.95118 5.64645 3.14645Z",fill:"currentColor"})],-1))})()}});function so(e){return o=>{o?e.value=o.$el:e.value=null}}var co={padding:"4px 0",optionIconSizeSmall:"14px",optionIconSizeMedium:"16px",optionIconSizeLarge:"16px",optionIconSizeHuge:"18px",optionSuffixWidthSmall:"14px",optionSuffixWidthMedium:"14px",optionSuffixWidthLarge:"16px",optionSuffixWidthHuge:"16px",optionIconSuffixWidthSmall:"32px",optionIconSuffixWidthMedium:"32px",optionIconSuffixWidthLarge:"36px",optionIconSuffixWidthHuge:"36px",optionPrefixWidthSmall:"14px",optionPrefixWidthMedium:"14px",optionPrefixWidthLarge:"16px",optionPrefixWidthHuge:"16px",optionIconPrefixWidthSmall:"36px",optionIconPrefixWidthMedium:"36px",optionIconPrefixWidthLarge:"40px",optionIconPrefixWidthHuge:"40px"};function uo(e){const{primaryColor:o,textColor2:r,dividerColor:n,hoverColor:t,popoverColor:i,invertedColor:l,borderRadius:s,fontSizeSmall:d,fontSizeMedium:h,fontSizeLarge:v,fontSizeHuge:k,heightSmall:w,heightMedium:K,heightLarge:P,heightHuge:_,textColor3:R,opacityDisabled:B}=e;return{...co,optionHeightSmall:w,optionHeightMedium:K,optionHeightLarge:P,optionHeightHuge:_,borderRadius:s,fontSizeSmall:d,fontSizeMedium:h,fontSizeLarge:v,fontSizeHuge:k,optionTextColor:r,optionTextColorHover:r,optionTextColorActive:o,optionTextColorChildActive:o,color:i,dividerColor:n,suffixColor:r,prefixColor:r,optionColorHover:t,optionColorActive:Ee(o,{alpha:.1}),groupHeaderTextColor:R,optionTextColorInverted:"#BBB",optionTextColorHoverInverted:"#FFF",optionTextColorActiveInverted:"#FFF",optionTextColorChildActiveInverted:"#FFF",colorInverted:l,dividerColorInverted:"#BBB",suffixColorInverted:"#BBB",prefixColorInverted:"#BBB",optionColorHoverInverted:o,optionColorActiveInverted:o,groupHeaderTextColorInverted:"#AAA",optionOpacityDisabled:B}}const po=je({name:"Dropdown",common:ge,peers:{Popover:Je},self:uo});function fo(e){const{textColorBase:o,opacity1:r,opacity2:n,opacity3:t,opacity4:i,opacity5:l}=e;return{color:o,opacity1Depth:r,opacity2Depth:n,opacity3Depth:t,opacity4Depth:i,opacity5Depth:l}}const ho={common:ge,self:fo};var vo=I("icon",`
 height: 1em;
 width: 1em;
 line-height: 1em;
 text-align: center;
 display: inline-block;
 position: relative;
 fill: currentColor;
`,[N("color-transition",{transition:"color .3s var(--n-bezier)"}),N("depth",{color:"var(--n-color)"},[F("svg",{opacity:"var(--n-opacity)",transition:"opacity .3s var(--n-bezier)"})]),F("svg",{height:"1em",width:"1em"})]);const mo={...re.props,depth:[String,Number],size:[Number,String],color:String,component:[Object,Function]},yo=A({_n_icon__:!0,name:"Icon",inheritAttrs:!1,props:mo,setup(e){const{mergedClsPrefixRef:o,inlineThemeDisabled:r}=Se(e),n=re("Icon","-icon",vo,ho,e,o),t=b(()=>{const{depth:l}=e,{common:{cubicBezierEaseInOut:s},self:d}=n.value;if(l!==void 0){const{color:h,[`opacity${l}Depth`]:v}=d;return{"--n-bezier":s,"--n-color":h,"--n-opacity":v}}return{"--n-bezier":s,"--n-color":"","--n-opacity":""}}),i=r?ke("icon",b(()=>`${e.depth||"d"}`),t,e):void 0;return{mergedClsPrefix:o,mergedStyle:b(()=>{const{size:l,color:s}=e;return{fontSize:ro(l),color:s}}),cssVars:r?void 0:t,themeClass:i==null?void 0:i.themeClass,onRender:i==null?void 0:i.onRender}},render(){var l,s,d;const{$parent:e,depth:o,mergedClsPrefix:r,component:n,onRender:t,themeClass:i}=this;return(l=e==null?void 0:e.$options)!=null&&l._n_icon__&&xe("icon","don't wrap `n-icon` inside `n-icon`"),t==null||t(),Z("i",X(this.$attrs,{role:"img",class:[`${r}-icon`,i,{[`${r}-icon--depth`]:o,[`${r}-icon--color-transition`]:o!==void 0}],style:[this.cssVars,this.mergedStyle]}),n?Z(n):(d=(s=this.$slots).default)==null?void 0:d.call(s))}}),me=ve("n-dropdown-menu"),ie=ve("n-dropdown"),we=ve("n-dropdown-option");var Ie=A({name:"DropdownDivider",props:{clsPrefix:{type:String,required:!0}},render(){return c(),g("div",{class:z(`${this.clsPrefix}-dropdown-divider`)},null,2)}});function fe(e,o){return e.type==="submenu"||e.type===void 0&&e[o]!==void 0}function bo(e){return e.type==="group"}function Ne(e){return e.type==="divider"}function wo(e){return e.type==="render"}function go(e,o,r){const n=j(e.value);let t=null;return he(e,i=>{t!==null&&window.clearTimeout(t),i===!0?r&&!r.value?n.value=!0:t=window.setTimeout(()=>{n.value=!0},o):n.value=!1}),n}var ze=A({name:"DropdownOption",props:{clsPrefix:{type:String,required:!0},tmNode:{type:Object,required:!0},parentKey:{type:[String,Number],default:null},placement:{type:String,default:"right-start"},props:Object,scrollable:Boolean},setup(e){const o=E(ie),{hoverKeyRef:r,keyboardKeyRef:n,lastToggledSubmenuKeyRef:t,pendingKeyPathRef:i,activeKeyPathRef:l,animatedRef:s,mergedShowRef:d,renderLabelRef:h,renderIconRef:v,labelFieldRef:k,childrenFieldRef:w,renderOptionRef:K,nodePropsRef:P,menuPropsRef:_}=o,R=E(we,null),B=E(me),M=E(Pe),Q=b(()=>e.tmNode.rawNode),J=b(()=>{const{value:a}=w;return fe(e.tmNode.rawNode,a)}),ae=b(()=>{const{disabled:a}=e.tmNode;return a}),de=b(()=>{if(!J.value)return!1;const{key:a,disabled:u}=e.tmNode;if(u)return!1;const{value:x}=r,{value:O}=n,{value:ue}=t,{value:H}=i;return x!==null?H.includes(a):O!==null?H.includes(a)&&H[H.length-1]!==a:ue!==null?H.includes(a):!1}),le=b(()=>n.value===null&&!s.value),se=go(de,300,le),ce=b(()=>!!(R!=null&&R.enteringSubmenuRef.value)),V=j(!1);G(we,{enteringSubmenuRef:V});function U(){V.value=!0}function Y(){V.value=!1}function D(){const{parentKey:a,tmNode:u}=e;u.disabled||d.value&&(t.value=a,n.value=null,r.value=u.key)}function p(){const{tmNode:a}=e;a.disabled||d.value&&r.value!==a.key&&D()}function f(a){if(e.tmNode.disabled||!d.value)return;const{relatedTarget:u}=a;u&&!be({target:u},"dropdownOption")&&!be({target:u},"scrollbarRail")&&(r.value=null)}function y(){const{value:a}=J,{tmNode:u}=e;d.value&&!a&&!u.disabled&&(o.doSelect(u.key,u.rawNode),o.doUpdateShow(!1))}return{labelField:k,renderLabel:h,renderIcon:v,siblingHasIcon:B.showIconRef,siblingHasSubmenu:B.hasSubmenuRef,menuProps:_,popoverBody:M,animated:s,mergedShowSubmenu:b(()=>se.value&&!ce.value),rawNode:Q,hasSubmenu:J,pending:ne(()=>{const{value:a}=i,{key:u}=e.tmNode;return a.includes(u)}),childActive:ne(()=>{const{value:a}=l,{key:u}=e.tmNode,x=a.findIndex(O=>u===O);return x===-1?!1:x<a.length-1}),active:ne(()=>{const{value:a}=l,{key:u}=e.tmNode,x=a.findIndex(O=>u===O);return x===-1?!1:x===a.length-1}),mergedDisabled:ae,renderOption:K,nodeProps:P,handleClick:y,handleMouseMove:p,handleMouseEnter:D,handleMouseLeave:f,handleSubmenuBeforeEnter:U,handleSubmenuAfterEnter:Y}},render(){var R;const{animated:e,rawNode:o,mergedShowSubmenu:r,clsPrefix:n,siblingHasIcon:t,siblingHasSubmenu:i,renderLabel:l,renderIcon:s,renderOption:d,nodeProps:h,props:v,scrollable:k}=this;let w=null;if(r){const B=(R=this.menuProps)==null?void 0:R.call(this,o,o.children);w=(M=>(c(),S(Ke,X({key:1},B,{clsPrefix:n,scrollable:this.scrollable,tmNodes:this.tmNode.children,parentKey:this.tmNode.key}),null,16,["clsPrefix","scrollable","tmNodes","parentKey"])))()}const K={class:[`${n}-dropdown-option-body`,this.pending&&`${n}-dropdown-option-body--pending`,this.active&&`${n}-dropdown-option-body--active`,this.childActive&&`${n}-dropdown-option-body--child-active`,this.mergedDisabled&&`${n}-dropdown-option-body--disabled`],onMousemove:this.handleMouseMove,onMouseenter:this.handleMouseEnter,onMouseleave:this.handleMouseLeave,onClick:this.handleClick},P=h==null?void 0:h(o),_=(c(),g("div",X({class:[`${n}-dropdown-option`,P==null?void 0:P.class],"data-dropdown-option":!0},P),[C(()=>Z("div",X(K,v),[(c(),g("div",{class:z([`${n}-dropdown-option-body__prefix`,t&&`${n}-dropdown-option-body__prefix--show-icon`])},[C(()=>[s?s(o):te(o.icon)])],2)),(c(),g("div",{"data-dropdown-option":!0,class:z(`${n}-dropdown-option-body__label`)},[l?(c(),g(L,{key:0},[C(()=>l(o))],64)):(c(),g(L,{key:1},[C(()=>te(o[this.labelField]??o.title))],64))],2)),(c(),g("div",{"data-dropdown-option":!0,class:z([`${n}-dropdown-option-body__suffix`,i&&`${n}-dropdown-option-body__suffix--has-submenu`])},[this.hasSubmenu?(c(),S(yo,{key:0},{_:1,default:Ce(()=>(c(),S(lo)))})):C(()=>null)],2))])),this.hasSubmenu?(c(),S(eo,{key:0},{default:()=>[(c(),S(Qe,null,{default:()=>(c(),g("div",{class:z(`${n}-dropdown-offset-container`)},[(c(),S(Ye,{show:this.mergedShowSubmenu,placement:this.placement,to:k&&this.popoverBody||void 0,teleportDisabled:!k},{default:()=>(c(),g("div",{class:z(`${n}-dropdown-menu-wrapper`)},[e?(c(),S(Ve,{key:0,onBeforeEnter:this.handleSubmenuBeforeEnter,onAfterEnter:this.handleSubmenuAfterEnter,name:"fade-in-scale-up-transition",appear:!0},{default:()=>w},1032,["onBeforeEnter","onAfterEnter"])):(c(),g(L,{key:1},[C(()=>w)],64))],2))},1032,["show","placement","to","teleportDisabled"]))],2))},1024))]},1024)):C(()=>null)],16));return d?d({node:_,option:o}):_}}),xo=A({name:"DropdownGroupHeader",props:{clsPrefix:{type:String,required:!0},tmNode:{type:Object,required:!0}},setup(){const{showIconRef:e,hasSubmenuRef:o}=E(me),{renderLabelRef:r,labelFieldRef:n,nodePropsRef:t,renderOptionRef:i}=E(ie);return{labelField:n,showIcon:e,hasSubmenu:o,renderLabel:r,nodeProps:t,renderOption:i}},render(){const{clsPrefix:e,hasSubmenu:o,showIcon:r,nodeProps:n,renderLabel:t,renderOption:i}=this,{rawNode:l}=this.tmNode,s=(c(),g("div",X({class:`${e}-dropdown-option`},n==null?void 0:n(l)),[q("div",{class:z(`${e}-dropdown-option-body ${e}-dropdown-option-body--group`)},[q("div",{"data-dropdown-option":!0,class:z([`${e}-dropdown-option-body__prefix`,r&&`${e}-dropdown-option-body__prefix--show-icon`])},[C(()=>te(l.icon))],2),q("div",{class:z(`${e}-dropdown-option-body__label`),"data-dropdown-option":!0},[t?(c(),g(L,{key:0},[C(()=>t(l))],64)):(c(),g(L,{key:1},[C(()=>te(l.title??l[this.labelField]))],64))],2),q("div",{class:z([`${e}-dropdown-option-body__suffix`,o&&`${e}-dropdown-option-body__suffix--has-submenu`]),"data-dropdown-option":!0},null,2)],2)],16));return i?i({node:s,option:l}):s}}),So=A({name:"NDropdownGroup",props:{clsPrefix:{type:String,required:!0},tmNode:{type:Object,required:!0},parentKey:{type:[String,Number],default:null}},render(){const{tmNode:e,parentKey:o,clsPrefix:r}=this,{children:n}=e;return c(),g(L,null,[(c(),S(xo,{clsPrefix:r,tmNode:e,key:e.key},null,8,["clsPrefix","tmNode"])),C(()=>n==null?void 0:n.map(t=>{const{rawNode:i}=t;return i.show===!1?null:Ne(i)?Z(Ie,{clsPrefix:r,key:t.key}):t.isGroup?(xe("dropdown","`group` node is not allowed to be put in `group` node."),null):(c(),S(ze,{clsPrefix:r,tmNode:t,parentKey:o,key:t.key},null,8,["clsPrefix","tmNode","parentKey"]))}))],64)}}),ko=A({name:"DropdownRenderOption",props:{tmNode:{type:Object,required:!0}},render(){const{rawNode:{render:e,props:o}}=this.tmNode;return Z("div",o,[e==null?void 0:e()])}}),Ke=A({name:"DropdownMenu",props:{scrollable:Boolean,showArrow:Boolean,arrowStyle:[String,Object],clsPrefix:{type:String,required:!0},tmNodes:{type:Array,default:()=>[]},parentKey:{type:[String,Number],default:null}},setup(e){const{renderIconRef:o,childrenFieldRef:r}=E(ie);G(me,{showIconRef:b(()=>{const t=o.value;return e.tmNodes.some(i=>{var s;if(i.isGroup)return(s=i.children)==null?void 0:s.some(({rawNode:d})=>t?t(d):d.icon);const{rawNode:l}=i;return t?t(l):l.icon})}),hasSubmenuRef:b(()=>{const{value:t}=r;return e.tmNodes.some(i=>{var s;if(i.isGroup)return(s=i.children)==null?void 0:s.some(({rawNode:d})=>fe(d,t));const{rawNode:l}=i;return fe(l,t)})})});const n=j(null);return G(qe,null),G(Ge,null),G(Pe,n),{bodyRef:n}},render(){const{parentKey:e,clsPrefix:o,scrollable:r}=this,n=this.tmNodes.map(t=>{const{rawNode:i}=t;return i.show===!1?null:wo(i)?(c(),S(ko,{tmNode:t,key:t.key},null,8,["tmNode"])):Ne(i)?(c(),S(Ie,{clsPrefix:o,key:t.key},null,8,["clsPrefix"])):bo(i)?(c(),S(So,{clsPrefix:o,tmNode:t,parentKey:e,key:t.key},null,8,["clsPrefix","tmNode","parentKey"])):(c(),S(ze,{clsPrefix:o,tmNode:t,parentKey:e,key:t.key,props:i.props,scrollable:r},null,8,["clsPrefix","tmNode","parentKey","props","scrollable"]))});return c(),g("div",{class:z([`${o}-dropdown-menu`,r&&`${o}-dropdown-menu--scrollable`]),ref:"bodyRef"},[r?(c(),S(Ue,{key:0,contentClass:`${o}-dropdown-menu__content`},{default:()=>n},1032,["contentClass"])):(c(),g(L,{key:1},[C(()=>n)],64)),this.showArrow?(c(),g(L,{key:2},[C(()=>oo({clsPrefix:o,arrowStyle:this.arrowStyle,arrowClass:void 0,arrowWrapperClass:void 0,arrowWrapperStyle:void 0}))],64)):C(()=>null)],2)}}),Co=I("dropdown-menu",`
 transform-origin: var(--v-transform-origin);
 background-color: var(--n-color);
 border-radius: var(--n-border-radius);
 box-shadow: var(--n-box-shadow);
 position: relative;
 transition:
 background-color .3s var(--n-bezier),
 box-shadow .3s var(--n-bezier);
`,[Xe(),I("dropdown-option",`
 position: relative;
 `,[F("a",`
 text-decoration: none;
 color: inherit;
 outline: none;
 `,[F("&::before",`
 content: "";
 position: absolute;
 left: 0;
 right: 0;
 top: 0;
 bottom: 0;
 `)]),I("dropdown-option-body",`
 display: flex;
 cursor: pointer;
 position: relative;
 height: var(--n-option-height);
 line-height: var(--n-option-height);
 font-size: var(--n-font-size);
 color: var(--n-option-text-color);
 transition: color .3s var(--n-bezier);
 `,[F("&::before",`
 content: "";
 position: absolute;
 top: 0;
 bottom: 0;
 left: 4px;
 right: 4px;
 transition: background-color .3s var(--n-bezier);
 border-radius: var(--n-border-radius);
 `),ye("disabled",[N("pending",`
 color: var(--n-option-text-color-hover);
 `,[T("prefix, suffix",`
 color: var(--n-option-text-color-hover);
 `),F("&::before","background-color: var(--n-option-color-hover);")]),N("active",`
 color: var(--n-option-text-color-active);
 `,[T("prefix, suffix",`
 color: var(--n-option-text-color-active);
 `),F("&::before","background-color: var(--n-option-color-active);")]),N("child-active",`
 color: var(--n-option-text-color-child-active);
 `,[T("prefix, suffix",`
 color: var(--n-option-text-color-child-active);
 `)])]),N("disabled",`
 cursor: not-allowed;
 opacity: var(--n-option-opacity-disabled);
 `),N("group",`
 font-size: calc(var(--n-font-size) - 1px);
 color: var(--n-group-header-text-color);
 `,[T("prefix",`
 width: calc(var(--n-option-prefix-width) / 2);
 `,[N("show-icon",`
 width: calc(var(--n-option-icon-prefix-width) / 2);
 `)])]),T("prefix",`
 width: var(--n-option-prefix-width);
 display: flex;
 justify-content: center;
 align-items: center;
 color: var(--n-prefix-color);
 transition: color .3s var(--n-bezier);
 z-index: 1;
 `,[N("show-icon",`
 width: var(--n-option-icon-prefix-width);
 `),I("icon",`
 font-size: var(--n-option-icon-size);
 `)]),T("label",`
 white-space: nowrap;
 flex: 1;
 z-index: 1;
 `),T("suffix",`
 box-sizing: border-box;
 flex-grow: 0;
 flex-shrink: 0;
 display: flex;
 justify-content: flex-end;
 align-items: center;
 min-width: var(--n-option-suffix-width);
 padding: 0 8px;
 transition: color .3s var(--n-bezier);
 color: var(--n-suffix-color);
 z-index: 1;
 `,[N("has-submenu",`
 width: var(--n-option-icon-suffix-width);
 `),I("icon",`
 font-size: var(--n-option-icon-size);
 `)]),I("dropdown-menu","pointer-events: all;")]),I("dropdown-offset-container",`
 pointer-events: none;
 position: absolute;
 left: 0;
 right: 0;
 top: -4px;
 bottom: -4px;
 `)]),I("dropdown-divider",`
 transition: background-color .3s var(--n-bezier);
 background-color: var(--n-divider-color);
 height: 1px;
 margin: 4px 0;
 `),I("dropdown-menu-wrapper",`
 transform-origin: var(--v-transform-origin);
 width: fit-content;
 `),F(">",[I("scrollbar",`
 height: inherit;
 max-height: inherit;
 `)]),ye("scrollable",`
 padding: var(--n-padding);
 `),N("scrollable",[T("content",`
 padding: var(--n-padding);
 `)])]);const Po={animated:{type:Boolean,default:!0},keyboard:{type:Boolean,default:!0},size:String,inverted:Boolean,placement:{type:String,default:"bottom"},onSelect:[Function,Array],options:{type:Array,default:()=>[]},menuProps:Function,showArrow:Boolean,renderLabel:Function,renderIcon:Function,renderOption:Function,nodeProps:Function,labelField:{type:String,default:"label"},keyField:{type:String,default:"key"},childrenField:{type:String,default:"children"},value:[String,Number]},Ro=Object.keys(Re),Io={...Re,...Po,...re.props};var _o=A({name:"Dropdown",inheritAttrs:!1,props:Io,setup(e){const o=j(!1),r=io($(e,"show"),o),n=b(()=>{const{keyField:p,childrenField:f}=e;return to(e.options,{getKey(y){return y[p]},getDisabled(y){return y.disabled===!0},getIgnored(y){return y.type==="divider"||y.type==="render"},getChildren(y){return y[f]}})}),t=b(()=>n.value.treeNodes),i=j(null),l=j(null),s=j(null),d=b(()=>i.value??l.value??s.value??null),h=b(()=>n.value.getPath(d.value).keyPath),v=b(()=>n.value.getPath(e.value).keyPath),k=ne(()=>e.keyboard&&r.value);ao({keydown:{ArrowUp:{prevent:!0,handler:le},ArrowRight:{prevent:!0,handler:de},ArrowDown:{prevent:!0,handler:se},ArrowLeft:{prevent:!0,handler:ae},Enter:{prevent:!0,handler:ce},Escape:J}},k);const{mergedClsPrefixRef:w,inlineThemeDisabled:K,mergedComponentPropsRef:P}=Se(e),_=b(()=>{var p,f;return e.size||((f=(p=P==null?void 0:P.value)==null?void 0:p.Dropdown)==null?void 0:f.size)||"medium"}),R=re("Dropdown","-dropdown",Co,po,e,w);G(ie,{labelFieldRef:$(e,"labelField"),childrenFieldRef:$(e,"childrenField"),renderLabelRef:$(e,"renderLabel"),renderIconRef:$(e,"renderIcon"),hoverKeyRef:i,keyboardKeyRef:l,lastToggledSubmenuKeyRef:s,pendingKeyPathRef:h,activeKeyPathRef:v,animatedRef:$(e,"animated"),mergedShowRef:r,nodePropsRef:$(e,"nodeProps"),renderOptionRef:$(e,"renderOption"),menuPropsRef:$(e,"menuProps"),doSelect:B,doUpdateShow:M}),he(r,p=>{!e.animated&&!p&&Q()});function B(p,f){const{onSelect:y}=e;y&&pe(y,p,f)}function M(p){const{"onUpdate:show":f,onUpdateShow:y}=e;f&&pe(f,p),y&&pe(y,p),o.value=p}function Q(){i.value=null,l.value=null,s.value=null}function J(){M(!1)}function ae(){U("left")}function de(){U("right")}function le(){U("up")}function se(){U("down")}function ce(){const p=V();p!=null&&p.isLeaf&&r.value&&(B(p.key,p.rawNode),M(!1))}function V(){const{value:p}=n,{value:f}=d;return!p||f===null?null:p.getNode(f)??null}function U(p){const{value:f}=d,{value:{getFirstAvailableNode:y}}=n;let a=null;if(f===null){const u=y();u!==null&&(a=u.key)}else{const u=V();if(u){let x;switch(p){case"down":x=u.getNext();break;case"up":x=u.getPrev();break;case"right":x=u.getChild();break;case"left":x=u.getParent()}x&&(a=x.key)}}a!==null&&(i.value=null,l.value=a)}const Y=b(()=>{const{inverted:p}=e,f=_.value,{common:{cubicBezierEaseInOut:y},self:a}=R.value,{padding:u,dividerColor:x,borderRadius:O,optionOpacityDisabled:ue,[W("optionIconSuffixWidth",f)]:H,[W("optionSuffixWidth",f)]:_e,[W("optionIconPrefixWidth",f)]:Be,[W("optionPrefixWidth",f)]:De,[W("fontSize",f)]:$e,[W("optionHeight",f)]:Ae,[W("optionIconSize",f)]:Te}=a,m={"--n-bezier":y,"--n-font-size":$e,"--n-padding":u,"--n-border-radius":O,"--n-option-height":Ae,"--n-option-prefix-width":De,"--n-option-icon-prefix-width":Be,"--n-option-suffix-width":_e,"--n-option-icon-suffix-width":H,"--n-option-icon-size":Te,"--n-divider-color":x,"--n-option-opacity-disabled":ue};return p?(m["--n-color"]=a.colorInverted,m["--n-option-color-hover"]=a.optionColorHoverInverted,m["--n-option-color-active"]=a.optionColorActiveInverted,m["--n-option-text-color"]=a.optionTextColorInverted,m["--n-option-text-color-hover"]=a.optionTextColorHoverInverted,m["--n-option-text-color-active"]=a.optionTextColorActiveInverted,m["--n-option-text-color-child-active"]=a.optionTextColorChildActiveInverted,m["--n-prefix-color"]=a.prefixColorInverted,m["--n-suffix-color"]=a.suffixColorInverted,m["--n-group-header-text-color"]=a.groupHeaderTextColorInverted):(m["--n-color"]=a.color,m["--n-option-color-hover"]=a.optionColorHover,m["--n-option-color-active"]=a.optionColorActive,m["--n-option-text-color"]=a.optionTextColor,m["--n-option-text-color-hover"]=a.optionTextColorHover,m["--n-option-text-color-active"]=a.optionTextColorActive,m["--n-option-text-color-child-active"]=a.optionTextColorChildActive,m["--n-prefix-color"]=a.prefixColor,m["--n-suffix-color"]=a.suffixColor,m["--n-group-header-text-color"]=a.groupHeaderTextColor),m}),D=K?ke("dropdown",b(()=>`${_.value[0]}${e.inverted?"i":""}`),Y,e):void 0;return{mergedClsPrefix:w,mergedTheme:R,mergedSize:_,tmNodes:t,mergedShow:r,handleAfterLeave:()=>{e.animated&&Q()},doUpdateShow:M,cssVars:K?void 0:Y,themeClass:D==null?void 0:D.themeClass,onRender:D==null?void 0:D.onRender}},render(){const e=(n,t,i,l,s)=>{var w;const{mergedClsPrefix:d,menuProps:h}=this;(w=this.onRender)==null||w.call(this);const v=(h==null?void 0:h(void 0,this.tmNodes.map(K=>K.rawNode)))||{},k={ref:so(t),class:[n,`${d}-dropdown`,`${d}-dropdown--${this.mergedSize}-size`,this.themeClass],clsPrefix:d,tmNodes:this.tmNodes,style:[...i,this.cssVars],showArrow:this.showArrow,arrowStyle:this.arrowStyle,scrollable:this.scrollable,onMouseenter:l,onMouseleave:s};return Z(Ke,X(this.$attrs,k,v))},{mergedTheme:o}=this,r={show:this.mergedShow,theme:o.peers.Popover,themeOverrides:o.peerOverrides.Popover,internalOnAfterLeave:this.handleAfterLeave,internalRenderBody:e,onUpdateShow:this.doUpdateShow,"onUpdate:show":void 0};return c(),S(no,Ze(this.$props,Ro,r),{_:1,trigger:Ce(()=>{var n,t;return(t=(n=this.$slots).default)==null?void 0:t.call(n)})},16)}});export{lo as C,_o as D,yo as N,so as c,po as d,ao as u};
