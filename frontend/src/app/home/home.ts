import { Component, inject } from '@angular/core';
import { Api } from '../service/api';

@Component({
  selector: 'app-home',
  imports: [],
  templateUrl: './home.html',
  styleUrl: './home.css',
})
export class Home {
  apiService = inject(Api);

  ngOnInit() {
    this.apiService.healthCheck().subscribe({
      next: (response) => {
        console.log(response)
      },
      error: err => {
        console.log(err)
      }
    })
  }
}
