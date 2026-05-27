import { get, post } from "./request";

const adminUserApi = {
  list(params) {
    return get("/api/v1/admin/user/admin/list", params);
  },

  create(data) {
    return post("/api/v1/admin/user/admin/create", data);
  },

  delete(data) {
    return post("/api/v1/admin/user/admin/delete", data);
  },
};

export default adminUserApi;
