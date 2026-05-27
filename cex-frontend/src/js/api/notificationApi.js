import { get, post } from "./request";

const notificationApi = {
  list(params, config = {}) {
    return get("/api/v1/user/notification/list", params, config);
  },

  unread(config = {}) {
    return get("/api/v1/user/notification/unread", undefined, config);
  },

  markRead(id, config = {}) {
    return post(`/api/v1/user/notification/${id}/read`, {}, config);
  },

  markAllRead(config = {}) {
    return post("/api/v1/user/notification/read-all", {}, config);
  },
};

export default notificationApi;
