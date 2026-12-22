import { inject, Service } from '@angular/core';
import { environment } from '../../environments/environment';
import { HttpClient } from '@angular/common/http';
import { UserRegistrationModel } from '../model/user-registration-model';
import { firstValueFrom } from 'rxjs';

@Service()
export class Api {
  private readonly apiEndpoint = environment.API_URL;
  private readonly httpClient = inject(HttpClient);

  healthCheck() {
    return this.httpClient.get<string>(this.apiEndpoint, {

    });
  }

  async registerUser(signupModel: UserRegistrationModel) {
    try {
      await firstValueFrom(this.httpClient.post(`${this.apiEndpoint}/api/register`, signupModel));
      console.log("Registering")
      return {
        ok: true as const,
      };
    } catch (error) {
      console.error('Registration failed:', error);

      return {
        ok: false as const,
        message: 'Failed to register user',
      };
    }
  }
}
