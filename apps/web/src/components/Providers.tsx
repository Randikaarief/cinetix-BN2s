"use client";

import React, { createContext, useContext, useState } from "react";
import {
  QueryClient,
  QueryClientProvider,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import { apiFetch, User } from "@/lib/api";

interface AuthContextValue {
  user: User | null;
  isLoading: boolean;
  selectedCity: string;
  setSelectedCity: (city: string) => void;
  refetchUser: () => Promise<void>;
  logout: () => Promise<void>;
}

const AuthContext = createContext<AuthContextValue>({
  user: null,
  isLoading: true,
  selectedCity: "",
  setSelectedCity: () => {},
  refetchUser: async () => {},
  logout: async () => {},
});

function AuthProvider({ children }: { children: React.ReactNode }) {
  const queryClient = useQueryClient();
  const [selectedCity, setSelectedCity] = useState("");

  const { data, isLoading, isError, refetch } = useQuery({
    queryKey: ["auth", "me"],
    queryFn: async () => {
      try {
        const res = await apiFetch<{ user: User }>("/me");
        return res.user;
      } catch {
        return null;
      }
    },
    retry: false,
    staleTime: 60_000,
  });

  const logout = async () => {
    try {
      await apiFetch("/auth/logout", { method: "POST" });
    } catch {
      // ignore network error on logout
    }
    queryClient.setQueryData(["auth", "me"], null);
    await queryClient.invalidateQueries({ queryKey: ["my-bookings"] });
  };

  // Explicit empty/error state guard for bootstrap auth state
  const currentUser = isError ? null : (data ?? null);

  return (
    <AuthContext.Provider
      value={{
        user: currentUser,
        isLoading,
        selectedCity,
        setSelectedCity,
        refetchUser: async () => {
          await refetch();
        },
        logout,
      }}
    >
      {children}
    </AuthContext.Provider>
  );
}

export function useAuth() {
  return useContext(AuthContext);
}

export function Providers({ children }: { children: React.ReactNode }) {
  const [queryClient] = useState(
    () =>
      new QueryClient({
        defaultOptions: {
          queries: {
            refetchOnWindowFocus: false,
            retry: 1,
          },
        },
      })
  );

  return (
    <QueryClientProvider client={queryClient}>
      <AuthProvider>{children}</AuthProvider>
    </QueryClientProvider>
  );
}
