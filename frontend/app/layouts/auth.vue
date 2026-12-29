<template>
  <main class="auth-bg"><slot /></main>
</template>
<style>
.auth-bg { min-height: 100svh; display: grid; place-items: center; padding: 20px 14px; background: radial-gradient(ellipse at 80% 20%,#e5fbd9,transparent 55%),#f5f6f6; }
.auth-bg .auth { display: grid; width: min(100%,440px); padding: clamp(22px,4vw,38px); gap: 16px; text-align: center; }
.auth .brand { justify-self: center; margin-bottom: 9px; }
.auth h1 { font-size: 28px; }
.auth h1 + p { margin: -8px 0 6px; }
.auth .field { text-align:left; }
.auth .btn { min-height:46px; font-size:14px; }
.auth .btn + .btn { margin-top:-6px; }
</style>
