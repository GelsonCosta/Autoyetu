import { z } from "zod";

export const loginSchema = z.object({
  email: z.string().email("Por favor insira um endereço de email válido"),
  password: z.string().min(1, "A palavra-passe é obrigatória"),
});

export type LoginFormValues = z.infer<typeof loginSchema>;

export const registerSchema = z.object({
  name: z.string().min(2, "O nome deve ter pelo menos 2 caracteres").max(50),
  email: z.string().email("Por favor insira um endereço de email válido"),
  password: z.string().min(6, "A palavra-passe deve ter pelo menos 6 caracteres"),
  confirmPassword: z.string(),
}).refine((data) => data.password === data.confirmPassword, {
  message: "As palavras-passe não coincidem",
  path: ["confirmPassword"],
});

export type RegisterFormValues = z.infer<typeof registerSchema>;
