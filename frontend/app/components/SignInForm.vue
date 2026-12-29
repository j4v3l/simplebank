<script setup lang="ts">
import { ArrowRight, Eye, EyeOff } from '@lucide/vue'
defineProps<{ register?: boolean }>()
const { signIn, pending, failure } = useSignIn()
const username = ref('')
const password = ref('')
const fullName = ref('')
const email = ref('')
const visible = ref(false)
</script>

<template>
  <form class="panel auth" @submit.prevent="register ? signIn('register', {username, password, full_name:fullName, email}) : signIn('login', {username, password})">
    <BankBrand />
    <h1>{{ register ? 'Create your account' : 'Welcome back' }}</h1>
    <p class="muted">{{ register ? 'Start with an empty wallet and add simulated funds.' : 'Log in to your SimpleBank account.' }}</p>
    <label v-if="register" class="field">Full name
      <input v-model.trim="fullName" autocomplete="name" required minlength="3" maxlength="100" pattern="[a-zA-Z ]+" title="Use letters and spaces only">
    </label>
    <label class="field">Username
      <input v-model.trim="username" required autocomplete="username" minlength="3" maxlength="100" pattern="[a-z0-9_]+" title="Use lowercase letters, digits and underscores" autocapitalize="none">
    </label>
    <label v-if="register" class="field">Email
      <input v-model.trim="email" type="email" autocomplete="email" required maxlength="200">
    </label>
    <div class="field">
      <label for="password">Password</label>
      <div class="password">
        <input id="password" v-model="password" :autocomplete="register ? 'new-password' : 'current-password'" :type="visible ? 'text' : 'password'" minlength="6" maxlength="72" required>
        <button type="button" :aria-label="visible ? 'Hide password' : 'Show password'" @click="visible = !visible">
          <component :is="visible ? EyeOff : Eye" :size="19" />
        </button>
      </div>
      <small v-if="register">Use at least six characters.</small>
    </div>
    <p v-if="failure" class="form-error" role="alert">{{ failure }}</p>
    <button class="btn" :disabled="pending">{{ pending ? 'Please wait…' : register ? 'Create account' : 'Log in' }} <ArrowRight :size="17" /></button>
    <button class="btn outline" type="button" :disabled="pending" @click="signIn('demo')">Try demo</button>
    <p class="muted">{{ register ? 'Already registered?' : 'New to SimpleBank?' }}
      <NuxtLink :to="register ? '/login' : '/register'" class="inline-link">{{ register ? 'Log in' : 'Sign up' }}</NuxtLink>
    </p>
  </form>
</template>

<style scoped>
.password { position: relative; }
.password input { padding-right:45px; }
.password button { position:absolute; inset:0 0 0 auto; width: 44px; display:grid; place-items:center; }
</style>
