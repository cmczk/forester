import { mount } from 'svelte'
import App from './App.svelte'
import { installButtonRipple } from './buttonRipple'

const target = document.getElementById('app')!
mount(App, { target })

const stopRipple = installButtonRipple(target)
import.meta.hot?.dispose(stopRipple)
