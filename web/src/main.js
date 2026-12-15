import { createApp } from 'vue'
import { createPinia } from 'pinia'
import App from './App.vue'
import './style.css'
import 'element-plus/es/components/message/style/css'
import './cloud.css'
createApp(App).use(createPinia()).mount('#app')
