import { Component, inject, signal } from '@angular/core';
import { UserRegistrationModel } from '../../model/user-registration-model';
import { email, form, FormField, FormRoot, required } from '@angular/forms/signals';
import { Api } from '../../service/api';

@Component({
  selector: 'app-register',
  imports: [FormField, FormRoot],
  templateUrl: './register.html',
  styleUrl: './register.css',
})
export class Register {
  registerModel = signal<UserRegistrationModel>({
    name: '',
    email: '',
    password: ''
  })

  readonly api = inject(Api);
  registerForm = form(this.registerModel, (schema) => {
    required(schema.email);
    email(schema.email);
    required(schema.name);
    required(schema.password);
  }, {
    submission: {
      action: async (field) => {
        const result = await this.registerUser(field().value())
        if (result.ok) {
          return;
        }

        return {kind: 'serverError', message: 'Failed to submit form'};
      }
    }
  })

  registerUser(registerModel: UserRegistrationModel) {
    return this.api.registerUser(registerModel);
  }
}
