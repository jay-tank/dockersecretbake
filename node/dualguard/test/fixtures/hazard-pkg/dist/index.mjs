const registry = new Map();
export class Widget {
  constructor(name) {
    this.name = name;
    registry.set(name, this);
  }
}
export { registry };
