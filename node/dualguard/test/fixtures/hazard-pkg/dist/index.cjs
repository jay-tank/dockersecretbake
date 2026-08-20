"use strict";
const registry = new Map();
class Widget {
  constructor(name) {
    this.name = name;
    registry.set(name, this);
  }
}
module.exports = { Widget, registry };
