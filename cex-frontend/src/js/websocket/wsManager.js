import { WS_PUBLIC_URL, WS_PRIVATE_URL, WS_OPTIONS } from "./wsConfig";
import TokenManager from "@/js/utils/token";

class WSManager {
  constructor(url, type) {
    this.ws = null;
    this.url = url;
    this.type = type;
    this.listeners = new Map();
    this.pendingMessages = [];
    this.subscriptions = new Set();
    this.subscriptionRefs = new Map();
    this.reconnectAttempts = 0;
  }

  connect() {
    if (
      this.ws &&
      (this.ws.readyState === WebSocket.OPEN ||
        this.ws.readyState === WebSocket.CONNECTING)
    ) {
      return;
    }

    let finalUrl = this.url;
    if (this.type === "Private") {
      const token = TokenManager.getToken();
      if (token) finalUrl += `?token=${token}`;
    }

    console.log(`[${this.type}] connecting ${finalUrl}`);
    this.ws = new WebSocket(finalUrl);

    this.ws.onopen = () => {
      console.log(`[${this.type}] connected`);
      this.reconnectAttempts = 0;
      this.flushPendingMessages();
      this.resubscribe();
    };

    this.ws.onmessage = (event) => {
      try {
        let msg = JSON.parse(event.data);
        if (typeof msg?.data === "string") {
          try {
            msg = { ...msg, data: JSON.parse(msg.data) };
          } catch (_) {}
        }

        const eventName =
          msg.event ??
          msg.Event ??
          msg.type ??
          msg.Type ??
          msg.channel ??
          msg.topic;
        const data = msg.data ?? msg.Data ?? msg.payload ?? msg.Payload ?? msg;

        if (!eventName) {
          console.warn(`[${this.type}] unknown event`, msg);
          return;
        }

        const listenerNames = [eventName];
        if (typeof eventName === "string" && eventName.includes(":")) {
          listenerNames.push(eventName.split(":")[0]);
        }

        const cbs = listenerNames.flatMap(
          (name) => this.listeners.get(name) || [],
        );
        if (cbs.length === 0) {
          console.debug(`[${this.type}] unhandled event ${eventName}`, data);
        }
        cbs.forEach((cb) => cb(data));
      } catch (e) {
        console.error(`[${this.type}] parse message failed`, e, event.data);
      }
    };

    this.ws.onclose = () => {
      console.log(`[${this.type}] disconnected, reconnecting...`);
      this.reconnect();
    };

    this.ws.onerror = (err) => {
      console.error(`[${this.type}] websocket error`, err);
    };
  }

  reconnect() {
    if (this.reconnectAttempts >= WS_OPTIONS.maxReconnectAttempts) {
      console.log(`[${this.type}] reconnect limit reached`);
      return;
    }

    setTimeout(() => {
      this.reconnectAttempts++;
      this.connect();
    }, WS_OPTIONS.reconnectInterval);
  }

  on(eventName, callback) {
    if (!this.listeners.has(eventName)) {
      this.listeners.set(eventName, []);
    }
    this.listeners.get(eventName).push(callback);

    return () => this.off(eventName, callback);
  }

  off(eventName, callback) {
    const cbs = this.listeners.get(eventName);
    if (!cbs) return;

    const next = cbs.filter((cb) => cb !== callback);
    if (next.length > 0) this.listeners.set(eventName, next);
    else this.listeners.delete(eventName);
  }

  send(eventName, data) {
    let payloadData = data;
    if (eventName === "subscribe") {
      payloadData = this.trackSubscriptions(data);
      if (!payloadData) return;
    }

    const payload = JSON.stringify({ event: eventName, data: payloadData });
    if (this.ws?.readyState === WebSocket.OPEN) {
      this.ws.send(payload);
      return;
    }

    this.pendingMessages.push(payload);
  }

  trackSubscriptions(data) {
    const topics = Array.isArray(data?.topics) ? data.topics : [];
    if (data?.op === "subscribe") {
      const changedTopics = [];
      topics.forEach((topic) => {
        const count = this.subscriptionRefs.get(topic) || 0;
        this.subscriptionRefs.set(topic, count + 1);
        this.subscriptions.add(topic);
        if (count === 0) changedTopics.push(topic);
      });
      return changedTopics.length > 0
        ? { ...data, topics: changedTopics }
        : null;
    }
    if (data?.op === "unsubscribe") {
      const changedTopics = [];
      topics.forEach((topic) => {
        const count = this.subscriptionRefs.get(topic) || 0;
        if (count <= 1) {
          this.subscriptionRefs.delete(topic);
          this.subscriptions.delete(topic);
          changedTopics.push(topic);
          return;
        }
        this.subscriptionRefs.set(topic, count - 1);
      });
      return changedTopics.length > 0
        ? { ...data, topics: changedTopics }
        : null;
    }
    return data;
  }

  flushPendingMessages() {
    if (this.ws?.readyState !== WebSocket.OPEN) return;
    const messages = this.pendingMessages.splice(0);
    messages.forEach((payload) => this.ws.send(payload));
  }

  resubscribe() {
    if (this.ws?.readyState !== WebSocket.OPEN || this.subscriptions.size === 0) {
      return;
    }

    this.ws.send(
      JSON.stringify({
        event: "subscribe",
        data: {
          op: "subscribe",
          topics: Array.from(this.subscriptions),
        },
      }),
    );
  }

  resubscribeTopics(topics) {
    if (this.ws?.readyState !== WebSocket.OPEN || !Array.isArray(topics)) {
      return;
    }
    const nextTopics = topics.filter((topic) => this.subscriptions.has(topic));
    if (nextTopics.length === 0) return;
    this.ws.send(
      JSON.stringify({
        event: "subscribe",
        data: {
          op: "subscribe",
          topics: nextTopics,
        },
      }),
    );
  }

  close() {
    if (this.ws) {
      this.ws.close();
      this.ws = null;
    }
  }
}

export const publicWS = new WSManager(WS_PUBLIC_URL, "Public");
export const privateWS = new WSManager(WS_PRIVATE_URL, "Private");
