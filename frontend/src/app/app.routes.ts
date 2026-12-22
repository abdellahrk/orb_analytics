import { Routes } from '@angular/router';
import { Home } from './home/home';
import { Register } from './component/register/register';

export const routes: Routes = [
  {
    path: '',
    component: Home,
  },
  {
    path: 'register',
    component: Register
  }
];
