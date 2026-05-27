import { post, get } from "./request";

const pairApi = {
  list(params) {
    return get("/api/v1/admin/pair/list", params);
  },
  create(data) {
    return post("/api/v1/admin/pair/create", data);
  },
  update(data) {
    return post("/api/v1/admin/pair/update", data);
  },
  // ✅ 删除接口接收对象 {id}
  delete(data) {
    return post("/api/v1/admin/pair/delete", data);
  },
};

export default pairApi;
