import axios, {
  AxiosError,
  AxiosInstance,
  AxiosResponse,
  InternalAxiosRequestConfig,
} from "axios";
import { camelKeys, snakeKeys } from "./case";
import { config } from "../config";
import AppConfig from "../config/types";

export interface GetUserResponse {
  id: number;
  name: string;
}

export interface CreateUserRequest {
  username: string;
  password: string;
  name: string;
}

export interface GetTokenResponse {
  token: string;
}

export interface GetRecipeIngredientResponse {
  id: number;
  ingredient: string;
  quantity: number;
  units: string;
  preparation: string;
}

export interface GetStepResponse {
  id: number;
  ordinal: number;
  instruction: string;
}

export interface GetRecipeResponse {
  id: number;
  title: string;
  description?: string;
  author: GetUserResponse;
  prepTime?: number;
  cookTime?: number;
  inactiveTime?: number;
  yieldQuantity: number;
  yieldUnits: string;
  minServings?: number;
  maxServings?: number;
  ingredients: Array<GetRecipeIngredientResponse>;
  steps: Array<GetStepResponse>;
}

export interface MutateRecipeIngredientRequest {
  id?: number;
  ingredient: string;
  quantity: number;
  units: string;
  preparation: string;
}

export interface MutateStepRequest {
  id?: number;
  ordinal: number;
  instruction: string;
}

export interface MutateRecipeRequest {
  id?: number;
  title: string;
  description?: string;
  prepTime?: number;
  cookTime?: number;
  inactiveTime?: number;
  yieldQuantity: number;
  yieldUnits: string;
  minServings?: number;
  maxServings?: number;
  ingredients: Array<MutateRecipeIngredientRequest>;
  steps: Array<MutateStepRequest>;
}

export interface GetMealPlanResponse {
  id: number;
  name: string;
  notes?: string;
  owner: GetUserResponse;
}

export interface MutateMealPlanRequest {
  name: string;
  notes?: string;
}

export interface ShoppingListAmount {
  quantity: number;
  units: string;
}

export interface ShoppingListItemResponse {
  ingredient: string;
  amounts: Array<ShoppingListAmount>;
  recipes: Array<string>;
}

export interface GetUnitResponse {
  name: string;
}

export interface BasicAuth {
  username: string;
  password: string;
  kind: "basic";
}

export interface BearerAuth {
  token: string;
  kind: "bearer";
}

export type Credentials = BasicAuth | BearerAuth;

export interface ErrorResponse {
  error: string;
  details?: string;
}

export interface ResponseMeta {
  page: number;
  size: number;
  pages: number;
  items: number;
}

export interface ApiResponse<T> {
  data: T;
  errors?: Array<ErrorResponse>;
  meta?: ResponseMeta;
}

class ApiClient {
  client: AxiosInstance;
  tokenExpirationCallback: VoidFunction;

  constructor(config: AppConfig) {
    this.client = axios.create({ baseURL: config.apiHost });
    this.client.defaults.headers.post["Content-Type"] = "application/json";
    this.tokenExpirationCallback = () => {};
    this.client.interceptors.response.use(
      (response: AxiosResponse): AxiosResponse => {
        if (
          response.data.data &&
          response.headers["content-type"].startsWith("application/json")
        ) {
          response.data.data = camelKeys(response.data.data);
        }

        return response;
      },
      (error: AxiosError): Promise<AxiosError> => {
        if (error.response) {
          if (error.response.status === 401) {
            this.tokenExpirationCallback();
          }
        }
        return Promise.reject(error);
      },
    );
    this.client.interceptors.request.use(
      (config: InternalAxiosRequestConfig): InternalAxiosRequestConfig => {
        const newConfig: InternalAxiosRequestConfig = { ...config };

        if (newConfig.headers["Content-Type"] === "multipart/form-data") {
          return newConfig;
        }

        if (config.params) {
          newConfig.params = snakeKeys(config.params);
        }

        if (config.data) {
          newConfig.data = snakeKeys(config.data);
        }

        return newConfig;
      },
    );
  }

  async createUser(request: CreateUserRequest): Promise<GetUserResponse> {
    return this.client
      .post<ApiResponse<GetUserResponse>>("/user", request)
      .then((response) => response.data.data);
  }

  async login(
    credentials: Credentials,
    tokenExpirationCallback: VoidFunction,
  ): Promise<GetTokenResponse> {
    switch (credentials.kind) {
      case "basic":
        return this.client
          .post<ApiResponse<GetTokenResponse>>(
            "/user/token",
            {},
            {
              auth: {
                username: credentials.username,
                password: credentials.password,
              },
            },
          )
          .then((response) => {
            this.client.defaults.headers.common["Authorization"] =
              `Bearer ${response.data.data.token}`;
            this.tokenExpirationCallback = tokenExpirationCallback;
            return response.data.data;
          });
      case "bearer":
        this.client.defaults.headers.common["Authorization"] =
          `Bearer ${credentials.token}`;
        this.tokenExpirationCallback = tokenExpirationCallback;
        return Promise.resolve({ token: credentials.token });
    }
  }

  logout() {
    this.client.defaults.headers.common["Authorization"] = "";
  }

  async getRecipes({
    page = 1,
    size = 10,
    search,
  }: { page?: number; size?: number; search?: string | null } = {}): Promise<
    ApiResponse<GetRecipeResponse[]>
  > {
    return this.client
      .get<ApiResponse<GetRecipeResponse[]>>("/recipe", {
        params: { page, size, search },
      })
      .then((response) => response.data);
  }

  async getRecipe(id: number): Promise<GetRecipeResponse> {
    return this.client
      .get<ApiResponse<GetRecipeResponse>>(`/recipe/${id}`)
      .then((response) => response.data.data);
  }

  async createRecipe(
    createRecipeRequest: MutateRecipeRequest,
  ): Promise<GetRecipeResponse> {
    return this.client
      .post<ApiResponse<GetRecipeResponse>>("/recipe", createRecipeRequest)
      .then((response) => response.data.data);
  }

  async updateRecipe(
    updateRecipeRequest: MutateRecipeRequest,
  ): Promise<GetRecipeResponse> {
    return this.client
      .post<
        ApiResponse<GetRecipeResponse>
      >(`/recipe/${updateRecipeRequest.id!}`, updateRecipeRequest)
      .then((response) => response.data.data);
  }

  async getMealPlans({
    page = 1,
    size = 10,
    search,
  }: { page?: number; size?: number; search?: string | null } = {}): Promise<
    ApiResponse<GetMealPlanResponse[]>
  > {
    return this.client
      .get<ApiResponse<GetMealPlanResponse[]>>("/mealplan", {
        params: { page, size, search },
      })
      .then((response) => response.data);
  }

  async getMealPlan(id: number): Promise<GetMealPlanResponse> {
    return this.client
      .get<ApiResponse<GetMealPlanResponse>>(`/mealplan/${id}`)
      .then((response) => response.data.data);
  }

  async createMealPlan(
    createMealPlanRequest: MutateMealPlanRequest,
  ): Promise<GetMealPlanResponse> {
    return this.client
      .post<
        ApiResponse<GetMealPlanResponse>
      >("/mealplan", createMealPlanRequest)
      .then((response) => response.data.data);
  }

  async updateMealPlan(
    id: number,
    updateMealPlanRequest: MutateMealPlanRequest,
  ): Promise<GetMealPlanResponse> {
    return this.client
      .post<
        ApiResponse<GetMealPlanResponse>
      >(`/mealplan/${id}`, updateMealPlanRequest)
      .then((response) => response.data.data);
  }

  async deleteMealPlan(id: number): Promise<GetMealPlanResponse> {
    return this.client
      .delete<ApiResponse<GetMealPlanResponse>>(`/mealplan/${id}`)
      .then((response) => response.data.data);
  }

  async getMealPlanRecipes(
    planId: number,
    {
      page = 1,
      size = 10,
      search,
    }: { page?: number; size?: number; search?: string | null } = {},
  ): Promise<ApiResponse<GetRecipeResponse[]>> {
    return this.client
      .get<ApiResponse<GetRecipeResponse[]>>(`/mealplan/${planId}/recipe`, {
        params: { page, size, search },
      })
      .then((response) => response.data);
  }

  async addRecipeToMealPlan(
    planId: number,
    recipeId: number,
  ): Promise<GetRecipeResponse> {
    return this.client
      .post<ApiResponse<GetRecipeResponse>>(`/mealplan/${planId}/recipe`, {
        recipe_id: recipeId,
      })
      .then((response) => response.data.data);
  }

  async removeRecipeFromMealPlan(
    planId: number,
    recipeId: number,
  ): Promise<GetRecipeResponse> {
    return this.client
      .delete<
        ApiResponse<GetRecipeResponse>
      >(`/mealplan/${planId}/recipe/${recipeId}`)
      .then((response) => response.data.data);
  }

  async getShoppingList(planId: number): Promise<ShoppingListItemResponse[]> {
    return this.client
      .get<
        ApiResponse<ShoppingListItemResponse[]>
      >(`/mealplan/${planId}/shopping-list`)
      .then((response) => response.data.data);
  }

  async getUnits(): Promise<Set<GetUnitResponse>> {
    return this.client
      .get<ApiResponse<Set<GetUnitResponse>>>("/recipe/unit")
      .then((response) => new Set(response.data.data));
  }
}

export const apiClient = new ApiClient(config);
